/* SPDX-License-Identifier: CC0-1.0
 * SPDX-FileContributor: Jaxxen & age-plugin-fido2-rk contributors
 */

package mock

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/hkdf"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"sync"
	"syscall"
	"time"
)

type User struct {
	ID          []byte
	Name        string
	DisplayName string
}

type Credential struct {
	ID          []byte
	RPID        string
	User        User
	Key         *ecdsa.PrivateKey
	CredRandUV  []byte
	CredRandUP  []byte
	OutputUV    []byte
	OutputUP    []byte
	CredProtect int
}

type Attester struct {
	Fmt   string
	Key   *ecdsa.PrivateKey
	Chain [][]byte
}

const permLBW = 0x10

type Authenticator struct {
	mu sync.Mutex

	Product      string
	AAGUID       [16]byte
	Firmware     uint64
	PIN          []byte
	PINRetries   int
	BuiltinUV    *bool
	UVRetries    int
	AlwaysUV     bool
	HMACSecretMC bool
	ReportSlots  bool
	Slots        int
	Versions     []string
	Attester     *Attester

	ForgeAssertionSig bool
	SkewSecondOutput  bool

	touchMode string
	release   chan struct{}
	waiting   bool
	scans     []bool
	requests  []byte
	cancels   int

	creds        []*Credential
	keyAgreement *ecdh.PrivateKey
	token        []byte
	tokenPerms   byte
	tokenRP      string
	tokenUP      bool
	wrongInARow  int
	powerCycle   bool
	nextQueue    []map[int]any
	enumQueue    []*Credential
	cidNext      uint32
}

func New() *Authenticator {
	a := &Authenticator{
		Product:    "mock authenticator",
		Firmware:   0x050800,
		PINRetries: 8,
		UVRetries:  3,
		Slots:      25,
		Versions:   []string{"FIDO_2_0", "FIDO_2_1"},
		touchMode:  "auto",
		release:    make(chan struct{}, 16),
		cidNext:    1,
	}
	copy(a.AAGUID[:], bytes.Repeat([]byte{0xaa}, 16))
	a.keyAgreement, _ = ecdh.P256().GenerateKey(rand.Reader)
	return a
}

func (a *Authenticator) Configure(fn func(*Authenticator)) {
	a.mu.Lock()
	defer a.mu.Unlock()
	fn(a)
}

func (a *Authenticator) Credentials() []*Credential {
	a.mu.Lock()
	defer a.mu.Unlock()
	return append([]*Credential(nil), a.creds...)
}

func (a *Authenticator) AddCredential(c *Credential) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.creds = append(a.creds, c)
}

func (a *Authenticator) Cancels() int {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.cancels
}

func (a *Authenticator) Requests() []byte {
	a.mu.Lock()
	defer a.mu.Unlock()
	return append([]byte(nil), a.requests...)
}

func (a *Authenticator) Waiting() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.waiting
}

func (a *Authenticator) SetTouch(mode string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.touchMode = mode
}

func (a *Authenticator) Release() { a.release <- struct{}{} }

func (a *Authenticator) QueueScans(results ...bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.scans = append(a.scans, results...)
}

func (a *Authenticator) PowerCycle() {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.powerCycle = false
	a.wrongInARow = 0
	a.token = nil
	a.keyAgreement, _ = ecdh.P256().GenerateKey(rand.Reader)
}

func (a *Authenticator) Socketpair() (int, error) {
	fds, err := syscall.Socketpair(syscall.AF_UNIX, syscall.SOCK_SEQPACKET|syscall.SOCK_CLOEXEC, 0)
	if err != nil {
		return -1, err
	}
	go a.Serve(fds[1])
	return fds[0], nil
}

func (a *Authenticator) Listen(path string) (func(), error) {
	fd, err := syscall.Socket(syscall.AF_UNIX, syscall.SOCK_SEQPACKET|syscall.SOCK_CLOEXEC, 0)
	if err != nil {
		return nil, err
	}
	if err := syscall.Bind(fd, &syscall.SockaddrUnix{Name: path}); err != nil {
		_ = syscall.Close(fd)
		return nil, err
	}
	if err := syscall.Listen(fd, 8); err != nil {
		_ = syscall.Close(fd)
		return nil, err
	}
	go func() {
		for {
			conn, _, err := syscall.Accept4(fd, syscall.SOCK_CLOEXEC)
			if err != nil {
				return
			}
			go a.Serve(conn)
		}
	}()
	return func() { _ = syscall.Shutdown(fd, syscall.SHUT_RDWR); _ = syscall.Close(fd) }, nil
}

type conn struct {
	fd      int
	packets chan []byte
	cancel  chan uint32
}

func (a *Authenticator) Serve(fd int) {
	defer func() { _ = syscall.Close(fd) }()
	c := &conn{fd: fd, packets: make(chan []byte, 64), cancel: make(chan uint32, 8)}
	go func() {
		defer close(c.packets)
		for {
			buf := make([]byte, 64)
			n, err := syscall.Read(fd, buf)
			if err != nil || n == 0 {
				return
			}
			if n >= 5 && buf[4] == 0x91 {
				a.mu.Lock()
				a.cancels++
				a.mu.Unlock()
				c.cancel <- binary.BigEndian.Uint32(buf[:4])
				continue
			}
			c.packets <- buf[:n]
		}
	}()
	for {
		cid, cmd, msg, ok := c.readMessage()
		if !ok {
			return
		}
		switch cmd {
		case 0x86:
			if len(msg) < 8 {
				c.write(cid, 0xbf, []byte{0x03})
				continue
			}
			a.mu.Lock()
			newCID := a.cidNext + 0x01020300
			a.cidNext++
			a.mu.Unlock()
			resp := append(append([]byte{}, msg[:8]...), 0, 0, 0, 0, 2, 5, 8, 0, 0x04)
			binary.BigEndian.PutUint32(resp[8:12], newCID)
			c.write(cid, 0x86, resp)
		case 0x81:
			c.write(cid, 0x81, msg)
		case 0x90:
			st, body := a.handle(c, cid, msg)
			c.write(cid, 0x90, append([]byte{byte(st)}, body...))
		default:
			c.write(cid, 0xbf, []byte{0x01})
		}
	}
}

func (c *conn) readMessage() (uint32, byte, []byte, bool) {
	for {
		p, ok := <-c.packets
		if !ok {
			return 0, 0, nil, false
		}
		if len(p) < 7 || p[4]&0x80 == 0 {
			continue
		}
		cid := binary.BigEndian.Uint32(p[:4])
		cmd := p[4]
		n := int(binary.BigEndian.Uint16(p[5:7]))
		msg := append([]byte{}, p[7:min(len(p), 7+n)]...)
		for len(msg) < n {
			q, ok := <-c.packets
			if !ok {
				return 0, 0, nil, false
			}
			if len(q) < 5 {
				return 0, 0, nil, false
			}
			msg = append(msg, q[5:min(len(q), 5+n-len(msg))]...)
		}
		return cid, cmd, msg, true
	}
}

func (c *conn) write(cid uint32, cmd byte, data []byte) {
	pkt := make([]byte, 64)
	binary.BigEndian.PutUint32(pkt[:4], cid)
	pkt[4] = cmd
	binary.BigEndian.PutUint16(pkt[5:7], uint16(len(data)))
	n := copy(pkt[7:], data)
	_, _ = syscall.Write(c.fd, pkt)
	data = data[n:]
	for seq := byte(0); len(data) > 0; seq++ {
		clear(pkt[4:])
		pkt[4] = seq
		n = copy(pkt[5:], data)
		_, _ = syscall.Write(c.fd, pkt)
		data = data[n:]
	}
}

func (a *Authenticator) userPresence(c *conn, cid uint32) status {
	a.mu.Lock()
	mode := a.touchMode
	a.mu.Unlock()
	switch mode {
	case "auto":
		return ok
	case "timeout":
		return errUserActionTimeout
	}
	a.mu.Lock()
	a.waiting = true
	a.mu.Unlock()
	defer func() {
		a.mu.Lock()
		a.waiting = false
		a.mu.Unlock()
	}()
	tick := time.NewTicker(50 * time.Millisecond)
	defer tick.Stop()
	limit := time.After(30 * time.Second)
	for {
		select {
		case <-a.release:
			return ok
		case got := <-c.cancel:
			if got == cid {
				return errKeepaliveCancel
			}
		case <-tick.C:
			c.write(cid, 0xbb, []byte{2})
		case <-limit:
			return errUserActionTimeout
		}
	}
}

func (a *Authenticator) handle(c *conn, cid uint32, msg []byte) (status, []byte) {
	if len(msg) == 0 {
		return errInvalidLength, nil
	}
	a.mu.Lock()
	a.requests = append(a.requests, msg[0])
	a.mu.Unlock()
	p := Map{}
	if len(msg) > 1 {
		var err error
		if p, err = decodeMap(msg[1:]); err != nil {
			return errInvalidCBOR, nil
		}
	}
	switch msg[0] {
	case 0x04:
		return ok, a.getInfo()
	case 0x06:
		return a.clientPIN(c, cid, p)
	case 0x01:
		return a.makeCredential(c, cid, p)
	case 0x02:
		return a.getAssertion(c, cid, p)
	case 0x08:
		a.mu.Lock()
		defer a.mu.Unlock()
		if len(a.nextQueue) == 0 {
			return errNotAllowed, nil
		}
		r := a.nextQueue[0]
		a.nextQueue = a.nextQueue[1:]
		return ok, enc(r)
	case 0x0A:
		return a.credMgmt(p)
	case 0x0B:
		return a.userPresence(c, cid), nil
	}
	return errInvalidCommand, nil
}

func (a *Authenticator) getInfo() []byte {
	a.mu.Lock()
	defer a.mu.Unlock()
	opts := map[string]bool{"rk": true, "up": true, "plat": false, "clientPin": a.PIN != nil, "credMgmt": true, "pinUvAuthToken": true, "makeCredUvNotRqd": true}
	if a.BuiltinUV != nil {
		opts["uv"] = *a.BuiltinUV
	}
	if a.AlwaysUV {
		opts["alwaysUv"] = true
	}
	ext := []string{"credProtect", "hmac-secret"}
	if a.HMACSecretMC {
		ext = append(ext, "hmac-secret-mc")
	}
	info := map[int]any{1: a.Versions, 2: ext, 3: a.AAGUID[:], 4: opts, 5: 1200, 6: []int{2, 1}, 7: 8, 8: 128, 14: a.Firmware}
	if a.ReportSlots {
		info[20] = a.Slots - len(a.creds)
	}
	return enc(info)
}

func (a *Authenticator) shared(platform Map) ([]byte, error) {
	x, y := platform.Bytes(-2), platform.Bytes(-3)
	pub, err := ecdh.P256().NewPublicKey(append(append([]byte{4}, x...), y...))
	if err != nil {
		return nil, err
	}
	z, err := a.keyAgreement.ECDH(pub)
	if err != nil {
		return nil, err
	}
	salt := make([]byte, 32)
	h, _ := hkdf.Key(sha256.New, z, salt, "CTAP2 HMAC key", 32)
	k, _ := hkdf.Key(sha256.New, z, salt, "CTAP2 AES key", 32)
	return append(h, k...), nil
}

func decrypt(shared, ct []byte) ([]byte, error) {
	if len(ct) < 32 || len(ct)%16 != 0 {
		return nil, errors.New("bad ciphertext")
	}
	block, _ := aes.NewCipher(shared[32:])
	out := make([]byte, len(ct)-16)
	cipher.NewCBCDecrypter(block, ct[:16]).CryptBlocks(out, ct[16:])
	return out, nil
}

func encrypt(shared, pt []byte) []byte {
	block, _ := aes.NewCipher(shared[32:])
	out := make([]byte, 16+len(pt))
	_, _ = rand.Read(out[:16])
	cipher.NewCBCEncrypter(block, out[:16]).CryptBlocks(out[16:], pt)
	return out
}

func mac(k, m []byte) []byte {
	h := hmac.New(sha256.New, k)
	h.Write(m)
	return h.Sum(nil)
}

func (a *Authenticator) clientPIN(c *conn, cid uint32, p Map) (status, []byte) {
	sub, _ := p.Int(2)
	a.mu.Lock()
	defer a.mu.Unlock()
	switch sub {
	case 1:
		if a.PIN == nil {
			return errPINNotSet, nil
		}
		return ok, enc(map[int]any{3: a.PINRetries, 4: a.powerCycle})
	case 7:
		return ok, enc(map[int]any{5: a.UVRetries})
	case 2:
		raw := a.keyAgreement.PublicKey().Bytes()
		return ok, enc(map[int]any{1: map[int]any{1: 2, 3: -25, -1: 1, -2: raw[1:33], -3: raw[33:]}})
	case 9, 6:
		ka := p.Sub(3)
		if ka == nil {
			return errMissingParameter, nil
		}
		shared, err := a.shared(ka)
		if err != nil {
			return errInvalidParameter, nil
		}
		perms, _ := p.Int(9)
		rp := p.Text(10)
		if sub == 9 {
			if a.PIN == nil {
				return errPINNotSet, nil
			}
			if a.PINRetries == 0 {
				return errPINBlocked, nil
			}
			if a.powerCycle {
				return errPINAuthBlocked, nil
			}
			hash, err := decrypt(shared, p.Bytes(6))
			want := sha256.Sum256(a.PIN)
			if err != nil || !bytes.Equal(hash, want[:16]) {
				a.PINRetries--
				a.wrongInARow++
				a.keyAgreement, _ = ecdh.P256().GenerateKey(rand.Reader)
				if a.PINRetries == 0 {
					return errPINBlocked, nil
				}
				if a.wrongInARow >= 3 {
					a.powerCycle = true
					return errPINAuthBlocked, nil
				}
				return errPINInvalid, nil
			}
			a.PINRetries = 8
			a.wrongInARow = 0
		} else {
			if a.BuiltinUV == nil || !*a.BuiltinUV {
				return errNotAllowed, nil
			}
			a.mu.Unlock()
			st := a.userPresence(c, cid)
			a.mu.Lock()
			if st != ok {
				return st, nil
			}
			pass := true
			if len(a.scans) > 0 {
				pass, a.scans = a.scans[0], a.scans[1:]
			}
			if !pass {
				a.UVRetries--
				if a.UVRetries == 0 {
					return errUVBlocked, nil
				}
				return errUVInvalid, nil
			}
			a.UVRetries = 3
		}
		a.token = make([]byte, 32)
		_, _ = rand.Read(a.token)
		a.tokenPerms, a.tokenRP, a.tokenUP = byte(perms), rp, sub != 9
		return ok, enc(map[int]any{2: encrypt(shared, a.token)})
	}
	return errInvalidParameter, nil
}

// CTAP 2.1 getUserPresentFlagValue: a built-in-UV token carries user presence.
func (a *Authenticator) presence(c *conn, cid uint32, withToken bool) status {
	a.mu.Lock()
	present := withToken && a.tokenUP
	a.mu.Unlock()
	if present {
		return ok
	}
	return a.userPresence(c, cid)
}

// CTAP 2.1 clearUserPresentFlag, clearUserVerifiedFlag and clearPinUvAuthTokenPermissionsExceptLbw.
func (a *Authenticator) consumeToken() {
	a.tokenPerms &= permLBW
	a.tokenUP = false
}

func (a *Authenticator) checkToken(param, msg []byte, perm byte, rp string) status {
	if a.token == nil || !hmac.Equal(param, mac(a.token, msg)) || a.tokenPerms&perm == 0 {
		return errPINAuthInvalid
	}
	if rp != "" {
		if a.tokenRP == "" {
			a.tokenRP = rp
		} else if a.tokenRP != rp {
			return errPINAuthInvalid
		}
	}
	return ok
}

func coseKey(pub *ecdsa.PublicKey) Raw {
	raw, _ := pub.Bytes()
	return enc(map[int]any{1: 2, 3: -7, -1: 1, -2: raw[1:33], -3: raw[33:]})
}

func authData(rp string, flags byte, cred *Credential, aaguid [16]byte, ext map[string]any) []byte {
	h := sha256.Sum256([]byte(rp))
	b := append(h[:], flags, 0, 0, 0, 1)
	if cred != nil {
		b = append(b, aaguid[:]...)
		b = binary.BigEndian.AppendUint16(b, uint16(len(cred.ID)))
		b = append(b, cred.ID...)
		b = append(b, coseKey(&cred.Key.PublicKey)...)
	}
	if len(ext) > 0 {
		b = append(b, enc(ext)...)
	}
	return b
}

func (a *Authenticator) hmacOutputs(cred *Credential, uv bool, in Map) ([]byte, error) {
	shared, err := a.shared(in.Sub(1))
	if err != nil {
		return nil, err
	}
	saltEnc, saltAuth := in.Bytes(2), in.Bytes(3)
	if !hmac.Equal(saltAuth, mac(shared[:32], saltEnc)) {
		return nil, errors.New("bad saltAuth")
	}
	salts, err := decrypt(shared, saltEnc)
	if err != nil || (len(salts) != 32 && len(salts) != 64) {
		return nil, errors.New("bad salts")
	}
	rnd, fixed := cred.CredRandUP, cred.OutputUP
	if uv {
		rnd, fixed = cred.CredRandUV, cred.OutputUV
	}
	var out []byte
	for i := 0; i < len(salts); i += 32 {
		o := mac(rnd, salts[i:i+32])
		if fixed != nil {
			o = append([]byte(nil), fixed...)
		}
		if i > 0 && a.SkewSecondOutput {
			o[0] ^= 1
		}
		out = append(out, o...)
	}
	return encrypt(shared, out), nil
}

func newCredential(rp string, user User, protect int) *Credential {
	c := &Credential{ID: make([]byte, 48), RPID: rp, User: user, CredProtect: protect, CredRandUV: make([]byte, 32), CredRandUP: make([]byte, 32)}
	_, _ = rand.Read(c.ID)
	_, _ = rand.Read(c.CredRandUV)
	_, _ = rand.Read(c.CredRandUP)
	c.Key, _ = ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	return c
}

func (a *Authenticator) makeCredential(c *conn, cid uint32, p Map) (status, []byte) {
	cdh := p.Bytes(1)
	rp := p.Sub(2).Text("id")
	u := p.Sub(3)
	if len(cdh) != 32 || rp == "" || u == nil {
		return errMissingParameter, nil
	}
	user := User{ID: u.Bytes("id"), Name: u.Text("name"), DisplayName: u.Text("displayName")}
	ext := p.Sub(6)
	opts := p.Sub(7)
	a.mu.Lock()
	if st := a.checkToken(p.Bytes(8), cdh, 0x01, rp); st != ok {
		a.mu.Unlock()
		return st, nil
	}
	if rk, _ := opts.Bool("rk"); !rk {
		a.mu.Unlock()
		return errUnsupportedOption, nil
	}
	if len(a.creds) >= a.Slots {
		a.mu.Unlock()
		return errKeyStoreFull, nil
	}
	a.mu.Unlock()
	supported := false
	for _, e := range p.List(4) {
		if m, isMap := e.(Map); isMap {
			if alg, _ := m.Int("alg"); alg == -7 {
				supported = true
			}
		}
	}
	if !supported {
		return errUnsupportedAlg, nil
	}
	if st := a.presence(c, cid, true); st != ok {
		return st, nil
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	a.consumeToken()
	protect := 1
	if v, has := ext.Int("credProtect"); has {
		protect = int(v)
	}
	cred := newCredential(rp, user, protect)
	for i, old := range a.creds {
		if old.RPID == rp && bytes.Equal(old.User.ID, user.ID) {
			a.creds = append(a.creds[:i], a.creds[i+1:]...)
			break
		}
	}
	a.creds = append(a.creds, cred)
	outExt := map[string]any{"credProtect": protect}
	if ext.Has("hmac-secret") {
		outExt["hmac-secret"] = true
	}
	if mc := ext.Sub("hmac-secret-mc"); mc != nil && a.HMACSecretMC {
		out, err := a.hmacOutputs(cred, true, mc)
		if err != nil {
			return errInvalidParameter, nil
		}
		outExt["hmac-secret-mc"] = out
	}
	ad := authData(rp, 0x01|0x04|0x40|0x80, cred, a.AAGUID, outExt)
	fmtName, stmt := "none", map[string]any{}
	if a.Attester != nil {
		fmtName = a.Attester.Fmt
		if fmtName != "none" {
			digest := sha256.Sum256(append(append([]byte{}, ad...), cdh...))
			key := a.Attester.Key
			if key == nil {
				key = cred.Key
			}
			sig, _ := ecdsa.SignASN1(rand.Reader, key, digest[:])
			stmt = map[string]any{"alg": -7, "sig": sig}
			if len(a.Attester.Chain) > 0 {
				stmt["x5c"] = a.Attester.Chain
			}
		}
	}
	return ok, enc(map[int]any{1: fmtName, 2: ad, 3: stmt})
}

func visible(c *Credential, uv, emptyList bool) bool {
	switch c.CredProtect {
	case 3:
		return uv
	case 2:
		return uv || !emptyList
	}
	return true
}

func (a *Authenticator) getAssertion(c *conn, cid uint32, p Map) (status, []byte) {
	rp := p.Text(1)
	cdh := p.Bytes(2)
	allow := p.List(3)
	ext := p.Sub(4)
	opts := p.Sub(5)
	if up, has := opts.Bool("up"); has && !up {
		return errUnsupportedOption, nil
	}
	a.mu.Lock()
	uv := false
	if p.Has(6) {
		if st := a.checkToken(p.Bytes(6), cdh, 0x02, rp); st != ok {
			a.mu.Unlock()
			return st, nil
		}
		uv = true
	} else if a.AlwaysUV {
		a.mu.Unlock()
		return errPUATRequired, nil
	}
	var found []*Credential
	for _, cr := range a.creds {
		if cr.RPID != rp || !visible(cr, uv, len(allow) == 0) {
			continue
		}
		if len(allow) == 0 {
			found = append(found, cr)
			continue
		}
		for _, e := range allow {
			if d, isMap := e.(Map); isMap && bytes.Equal(d.Bytes("id"), cr.ID) {
				found = append(found, cr)
			}
		}
	}
	a.mu.Unlock()
	if len(found) == 0 {
		return errNoCredentials, nil
	}
	if st := a.presence(c, cid, uv); st != ok {
		return st, nil
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	a.consumeToken()
	a.nextQueue = nil
	var first map[int]any
	for i, cr := range found {
		outExt := map[string]any{}
		if in := ext.Sub("hmac-secret"); in != nil {
			out, err := a.hmacOutputs(cr, uv, in)
			if err != nil {
				return errInvalidParameter, nil
			}
			outExt["hmac-secret"] = out
		}
		flags := byte(0x01)
		if uv {
			flags |= 0x04
		}
		if len(outExt) > 0 {
			flags |= 0x80
		}
		ad := authData(rp, flags, nil, a.AAGUID, outExt)
		digest := sha256.Sum256(append(append([]byte{}, ad...), cdh...))
		key := cr.Key
		if a.ForgeAssertionSig {
			key, _ = ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
		}
		sig, _ := ecdsa.SignASN1(rand.Reader, key, digest[:])
		user := map[string]any{"id": cr.User.ID}
		if uv && len(allow) == 0 {
			if cr.User.Name != "" {
				user["name"] = cr.User.Name
			}
			if cr.User.DisplayName != "" {
				user["displayName"] = cr.User.DisplayName
			}
		}
		r := map[int]any{1: map[string]any{"id": cr.ID, "type": "public-key"}, 2: ad, 3: sig, 4: user}
		if i == 0 {
			if len(found) > 1 {
				r[5] = len(found)
			}
			first = r
		} else {
			a.nextQueue = append(a.nextQueue, r)
		}
	}
	return ok, enc(first)
}

func (a *Authenticator) credMgmt(p Map) (status, []byte) {
	sub, _ := p.Int(1)
	a.mu.Lock()
	defer a.mu.Unlock()
	authMsg := []byte{byte(sub)}
	if params := p.Sub(2); params != nil {
		authMsg = append(authMsg, encMapValue(params)...)
	}
	param := p.Bytes(4)
	switch sub {
	case 1, 2:
		if st := a.checkToken(param, authMsg, 0x04, ""); st != ok {
			return st, nil
		}
		if a.tokenRP != "" {
			return errPINAuthInvalid, nil
		}
		if sub == 1 {
			return ok, enc(map[int]any{1: len(a.creds), 2: a.Slots - len(a.creds)})
		}
		return errInvalidCommand, nil
	case 4:
		hash := p.Sub(2).Bytes(1)
		rp := ""
		for _, cr := range a.creds {
			if h := sha256.Sum256([]byte(cr.RPID)); bytes.Equal(h[:], hash) {
				rp = cr.RPID
			}
		}
		if st := a.checkToken(param, authMsg, 0x04, rp); st != ok {
			return st, nil
		}
		a.enumQueue = nil
		for _, cr := range a.creds {
			if cr.RPID == rp && rp != "" {
				a.enumQueue = append(a.enumQueue, cr)
			}
		}
		if len(a.enumQueue) == 0 {
			return errNoCredentials, nil
		}
		return ok, a.enumEntry(len(a.enumQueue))
	case 5:
		if len(a.enumQueue) == 0 {
			return errNotAllowed, nil
		}
		return ok, a.enumEntry(0)
	case 6:
		id := p.Sub(2).Sub(2).Bytes("id")
		for i, cr := range a.creds {
			if bytes.Equal(cr.ID, id) {
				if st := a.checkToken(param, authMsg, 0x04, cr.RPID); st != ok {
					return st, nil
				}
				a.creds = append(a.creds[:i], a.creds[i+1:]...)
				return ok, nil
			}
		}
		return errNoCredentials, nil
	}
	return errInvalidParameter, nil
}

func (a *Authenticator) enumEntry(total int) []byte {
	cr := a.enumQueue[0]
	a.enumQueue = a.enumQueue[1:]
	user := map[string]any{"id": cr.User.ID}
	if cr.User.Name != "" {
		user["name"] = cr.User.Name
	}
	if cr.User.DisplayName != "" {
		user["displayName"] = cr.User.DisplayName
	}
	r := map[int]any{6: user, 7: map[string]any{"id": cr.ID, "type": "public-key"}, 8: coseKey(&cr.Key.PublicKey), 10: cr.CredProtect}
	if total > 0 {
		r[9] = total
	}
	return enc(r)
}

func encMapValue(m Map) []byte {
	conv := map[int]any{}
	other := map[string]any{}
	for k, v := range m {
		switch kk := k.(type) {
		case int64:
			conv[int(kk)] = toEncodable(v)
		case string:
			other[kk] = toEncodable(v)
		}
	}
	if len(other) > 0 {
		return enc(other)
	}
	return enc(conv)
}

func toEncodable(v any) any {
	switch x := v.(type) {
	case Map:
		return Raw(encMapValue(x))
	case []any:
		out := make([]any, 0, len(x))
		for _, e := range x {
			out = append(out, toEncodable(e))
		}
		return out
	}
	return v
}
