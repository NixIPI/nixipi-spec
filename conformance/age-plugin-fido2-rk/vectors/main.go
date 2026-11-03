/* SPDX-License-Identifier: CC0-1.0
 * SPDX-FileContributor: Jaxxen & age-plugin-fido2-rk contributors
 */

package main

import (
	"bytes"
	"crypto/hkdf"
	"crypto/hpke"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const (
	rpID         = "age-plugin-fido2-rk"
	recipientHRP = "age1fido2-rk"
	identityHRP  = "AGE-PLUGIN-FIDO2-RK-"
	fileKeyInfo  = "age-plugin-fido2-rk/v1/mlkem1024p384/file-key"
)

var kinds = map[byte]string{0x00: "mlkem1024p384", 0x10: "mlkem768x25519", 0x20: "x25519", 0x30: "symmetric"}
var tokens = map[byte]string{0x00: "PQ1024", 0x10: "PQ768", 0x20: "X25519", 0x30: "Sym"}

func salt() []byte {
	s := sha256.Sum256([]byte("age-plugin-fido2-rk/v1/salt"))
	return s[:]
}

func info(flags byte) string {
	return "age-plugin-fido2-rk/v1/" + kinds[flags&0x30] + "/flags=" + fmt.Sprintf("%02x", flags)
}

func output(n int) []byte {
	h := sha256.Sum256([]byte(fmt.Sprintf("age-plugin-fido2-rk conformance hmac output %d", n)))
	return h[:]
}

func platformSet(flags byte) string {
	s := ""
	if flags&0x08 != 0 {
		s += "macOS+"
	}
	if flags&0x04 != 0 {
		s += "Windows+"
	}
	return s + "Linux"
}

func displayName(label string, flags byte) string {
	short := strings.NewReplacer("macOS", "mac", "Windows", "Win").Replace(platformSet(flags))
	s := "Age - " + short + " - " + tokens[flags&0x30]
	if label != "" {
		s = label + " - " + s
	}
	if flags&0x01 == 0 {
		s += " - no-UV"
	}
	return s
}

type ageTool struct{ keygen string }

func (a ageTool) recipient(identity string) (string, error) {
	cmd := exec.Command(a.keygen, "-y")
	cmd.Stdin = strings.NewReader(identity + "\n")
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("age-keygen -y: %w", err)
	}
	return strings.TrimSpace(string(out)), nil
}

type derivation struct {
	Flags           string   `json:"flags"`
	Kind            string   `json:"kind"`
	HMACOutput      string   `json:"hmacOutput"`
	Info            string   `json:"info"`
	Seed            string   `json:"seed"`
	PublicKey       string   `json:"publicKey"`
	Recipient       string   `json:"recipient"`
	Fingerprint     string   `json:"fingerprint"`
	Labels          []string `json:"labels"`
	NativeRecipient string   `json:"nativeRecipient,omitempty"`
}

func fingerprint(r string) string {
	sum := sha256.Sum256([]byte(r))
	h := hex.EncodeToString(sum[:16])
	var g []string
	for i := 0; i < 32; i += 4 {
		g = append(g, h[i:i+4])
	}
	return "fp: " + strings.Join(g, " ")
}

func derive(a ageTool, flags byte, h []byte) (derivation, error) {
	seed, err := hkdf.Key(sha256.New, h, nil, info(flags), 32)
	if err != nil {
		return derivation{}, err
	}
	d := derivation{Flags: fmt.Sprintf("%02x", flags), Kind: kinds[flags&0x30], HMACOutput: hex.EncodeToString(h), Info: info(flags), Seed: hex.EncodeToString(seed), Labels: []string{}}
	var pub []byte
	switch flags & 0x30 {
	case 0x00:
		k, err := hpke.MLKEM1024P384().DeriveKeyPair(seed)
		if err != nil {
			return d, err
		}
		pub = k.PublicKey().Bytes()
		d.Labels = []string{"postquantum"}
	case 0x10, 0x20:
		hrp := "AGE-SECRET-KEY-PQ-"
		if flags&0x30 == 0x20 {
			hrp = "AGE-SECRET-KEY-"
		}
		native, err := a.recipient(encodeBech32(hrp, seed))
		if err != nil {
			return d, err
		}
		if _, pub, err = decodeBech32(native); err != nil {
			return d, err
		}
		if flags&0x01 != 0 {
			d.NativeRecipient = native
		}
		if flags&0x30 == 0x10 {
			d.Labels = []string{"postquantum"}
		}
	}
	d.PublicKey = hex.EncodeToString(pub)
	d.Recipient = encodeBech32(recipientHRP, append([]byte{1, flags}, pub...))
	d.Fingerprint = fingerprint(d.Recipient)
	return d, nil
}

type userID struct {
	Flags       string `json:"flags"`
	Random      string `json:"random"`
	Day         int    `json:"day"`
	UserID      string `json:"userId"`
	PlatformSet string `json:"platformSet"`
	Valid       bool   `json:"valid"`
	Reason      string `json:"reason,omitempty"`
}

func userIDs() []userID {
	random := bytes.Repeat([]byte{0x5a}, 14)
	mk := func(flags byte, set string, version byte) []byte {
		b := append([]byte{version, flags}, random...)
		b = binary.BigEndian.AppendUint16(b, 20744)
		return append(b, set...)
	}
	var out []userID
	for _, f := range []byte{0x03, 0x01, 0x02, 0x00, 0x13, 0x23, 0x33, 0x30} {
		out = append(out, userID{Flags: fmt.Sprintf("%02x", f), Random: hex.EncodeToString(random), Day: 20744, UserID: hex.EncodeToString(mk(f, platformSet(f), 1)), PlatformSet: platformSet(f), Valid: true})
	}
	for _, bad := range []struct {
		flags  byte
		set    string
		ver    byte
		reason string
	}{
		{0x07, "Windows+Linux", 1, "flag bit 2 is reserved in v1"},
		{0x0b, "macOS+Linux", 1, "flag bit 3 is reserved in v1"},
		{0x43, "Linux", 1, "flag bit 6 is reserved"},
		{0x03, "Windows+Linux", 1, "platform set does not match the flags"},
		{0x03, "linux", 1, "platform set does not match the flags"},
		{0x03, "Linux", 2, "unknown version"},
	} {
		out = append(out, userID{Flags: fmt.Sprintf("%02x", bad.flags), Random: hex.EncodeToString(random), Day: 20744, UserID: hex.EncodeToString(mk(bad.flags, bad.set, bad.ver)), PlatformSet: bad.set, Valid: false, Reason: bad.reason})
	}
	return out
}

type nameCase struct {
	Label       string `json:"label"`
	Flags       string `json:"flags"`
	DisplayName string `json:"displayName"`
}

func names() []nameCase {
	var out []nameCase
	for _, c := range []struct {
		label string
		flags byte
	}{
		{"laptop", 0x03}, {"", 0x03}, {"ci", 0x13}, {"ci-touch", 0x22}, {"vault", 0x33}, {strings.Repeat("ü", 12) + "x", 0x2e},
	} {
		out = append(out, nameCase{Label: c.label, Flags: fmt.Sprintf("%02x", c.flags), DisplayName: displayName(c.label, c.flags)})
	}
	return out
}

type identities struct {
	Empty       string            `json:"empty"`
	NativeOptIn string            `json:"nativeOptIn"`
	Pinned      []pinnedCase      `json:"pinned"`
	EmptyUpper  string            `json:"emptyFromHRP"`
	Constants   map[string]string `json:"constants"`
}

type pinnedCase struct {
	Kind         string `json:"kind"`
	Flags        string `json:"flags"`
	CredentialID string `json:"credentialId"`
	Identity     string `json:"identity"`
}

func identityVectors() identities {
	id := bytes.Repeat([]byte{0xc1}, 48)
	ids := identities{
		Empty:       encodeBech32(identityHRP, nil),
		NativeOptIn: encodeBech32(identityHRP, []byte{1, 1}),
		Constants: map[string]string{
			"salt":     hex.EncodeToString(salt()),
			"rpIdHash": fmt.Sprintf("%x", sha256.Sum256([]byte(rpID))),
		},
	}
	ids.EmptyUpper = ids.Empty
	for _, c := range []struct {
		kind  byte
		flags byte
	}{{2, 0x03}, {2, 0x22}, {3, 0x13}, {3, 0x23}} {
		ids.Pinned = append(ids.Pinned, pinnedCase{Kind: fmt.Sprintf("%02x", c.kind), Flags: fmt.Sprintf("%02x", c.flags), CredentialID: hex.EncodeToString(id), Identity: encodeBech32(identityHRP, append([]byte{1, c.kind, c.flags}, id...))})
	}
	return ids
}

type stanzaCase struct {
	Flags      string   `json:"flags"`
	HMACOutput string   `json:"hmacOutput"`
	FileKey    string   `json:"fileKey"`
	Type       string   `json:"type"`
	Args       []string `json:"args"`
	Body       string   `json:"body"`
}

type symmetricCase struct {
	Flags       string   `json:"flags"`
	Salt        string   `json:"salt"`
	HMACOutput  string   `json:"hmacOutput"`
	Info        string   `json:"info"`
	WrappingKey string   `json:"wrappingKey"`
	FileKey     string   `json:"fileKey"`
	Type        string   `json:"type"`
	Args        []string `json:"args"`
	Body        string   `json:"body"`
}

var b64 = base64.RawStdEncoding

func uvArg(flags byte) string {
	if flags&0x01 != 0 {
		return "uv"
	}
	return "up"
}

func symmetricVectors() ([]symmetricCase, error) {
	var out []symmetricCase
	for i, f := range []byte{0x33, 0x32, 0x31} {
		s := sha256.Sum256([]byte(fmt.Sprintf("age-plugin-fido2-rk conformance symmetric salt %d", i)))
		h := output(100 + i)
		k, err := hkdf.Key(sha256.New, h, nil, info(f), 32)
		if err != nil {
			return nil, err
		}
		fk := bytes.Repeat([]byte{byte(0xf0 + i)}, 16)
		body := sealChaCha(k, make([]byte, 12), fk, nil)
		out = append(out, symmetricCase{Flags: fmt.Sprintf("%02x", f), Salt: hex.EncodeToString(s[:]), HMACOutput: hex.EncodeToString(h), Info: info(f), WrappingKey: hex.EncodeToString(k), FileKey: hex.EncodeToString(fk), Type: "fido2-rk", Args: []string{"1", uvArg(f), "sym", b64.EncodeToString(s[:])}, Body: b64.EncodeToString(body)})
	}
	return out, nil
}

func sealStanzas(ds []derivation) ([]stanzaCase, error) {
	var out []stanzaCase
	for i, d := range ds {
		if d.Kind != "mlkem1024p384" {
			continue
		}
		pub, _ := hex.DecodeString(d.PublicKey)
		pk, err := hpke.MLKEM1024P384().NewPublicKey(pub)
		if err != nil {
			return nil, err
		}
		fk := bytes.Repeat([]byte{byte(0xa0 + i)}, 16)
		sealed, err := hpke.Seal(pk, hpke.HKDFSHA384(), hpke.AES256GCM(), []byte(fileKeyInfo), fk)
		if err != nil {
			return nil, err
		}
		flags, _ := hex.DecodeString(d.Flags)
		out = append(out, stanzaCase{Flags: d.Flags, HMACOutput: d.HMACOutput, FileKey: hex.EncodeToString(fk), Type: "fido2-rk", Args: []string{"1", uvArg(flags[0]), b64.EncodeToString(sealed[:1665])}, Body: b64.EncodeToString(sealed[1665:])})
	}
	return out, nil
}

func checkStanzas(path string) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var cases []stanzaCase
	if err := json.Unmarshal(raw, &cases); err != nil {
		return err
	}
	if len(cases) == 0 {
		return errors.New("stanzas.json holds no case")
	}
	for _, c := range cases {
		flags, _ := hex.DecodeString(c.Flags)
		h, _ := hex.DecodeString(c.HMACOutput)
		seed, _ := hkdf.Key(sha256.New, h, nil, info(flags[0]), 32)
		k, err := hpke.MLKEM1024P384().DeriveKeyPair(seed)
		if err != nil {
			return err
		}
		enc, err := b64.DecodeString(c.Args[2])
		if err != nil {
			return err
		}
		body, err := b64.DecodeString(c.Body)
		if err != nil {
			return err
		}
		fk, err := hpke.Open(k, hpke.HKDFSHA384(), hpke.AES256GCM(), []byte(fileKeyInfo), append(enc, body...))
		if err != nil || hex.EncodeToString(fk) != c.FileKey {
			return fmt.Errorf("stanza for flags %s does not open to its file key", c.Flags)
		}
	}
	return nil
}

func selfTest() error {
	key := make([]byte, 32)
	for i := range key {
		key[i] = byte(0x80 + i)
	}
	nonce := []byte{7, 0, 0, 0, 0x40, 0x41, 0x42, 0x43, 0x44, 0x45, 0x46, 0x47}
	aad := []byte{0x50, 0x51, 0x52, 0x53, 0xc0, 0xc1, 0xc2, 0xc3, 0xc4, 0xc5, 0xc6, 0xc7}
	pt := []byte("Ladies and Gentlemen of the class of '99: If I could offer you only one tip for the future, sunscreen would be it.")
	sealed := sealChaCha(key, nonce, pt, aad)
	if hex.EncodeToString(sealed[:8]) != "d31a8d34648e60db" || hex.EncodeToString(sealed[len(sealed)-16:]) != "1ae10b594f09e26a7e902ecbd0600691" {
		return errors.New("ChaCha20-Poly1305 fails RFC 8439's test vector")
	}
	if back, err := openChaCha(key, nonce, sealed, aad); err != nil || !bytes.Equal(back, pt) {
		return errors.New("ChaCha20-Poly1305 does not open its own output")
	}
	if encodeBech32(identityHRP, nil) != "AGE-PLUGIN-FIDO2-RK-1PE25CT" {
		return errors.New("bech32 does not reproduce the empty identity")
	}
	return nil
}

func main() {
	out := flag.String("out", "testdata/vectors", "directory to write the vectors to")
	keygen := flag.String("age-keygen", "age-keygen", "the age-keygen binary to derive age recipients with")
	check := flag.Bool("check", false, "regenerate the deterministic vectors, compare them with -out, and verify the sealed stanzas")
	flag.Parse()
	if err := run(*out, ageTool{keygen: *keygen}, *check); err != nil {
		fmt.Fprintln(os.Stderr, "vectors:", err)
		os.Exit(1)
	}
}

func run(dir string, a ageTool, check bool) error {
	if err := selfTest(); err != nil {
		return err
	}
	var ds []derivation
	for i, f := range []byte{0x03, 0x01, 0x02, 0x13, 0x11, 0x23, 0x21, 0x22, 0x20} {
		d, err := derive(a, f, output(i%3))
		if err != nil {
			return err
		}
		ds = append(ds, d)
	}
	sym, err := symmetricVectors()
	if err != nil {
		return err
	}
	files := map[string]any{
		"derivations.json":   ds,
		"user-id.json":       userIDs(),
		"display-names.json": names(),
		"identities.json":    identityVectors(),
		"symmetric.json":     sym,
	}
	for name, v := range files {
		b, err := json.MarshalIndent(v, "", "  ")
		if err != nil {
			return err
		}
		b = append(b, '\n')
		path := filepath.Join(dir, name)
		if check {
			old, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			if !bytes.Equal(old, b) {
				return fmt.Errorf("%s differs from its regeneration", path)
			}
			continue
		}
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(path, b, 0o644); err != nil {
			return err
		}
	}
	stanzaPath := filepath.Join(dir, "stanzas.json")
	if check {
		return checkStanzas(stanzaPath)
	}
	st, err := sealStanzas(ds)
	if err != nil {
		return err
	}
	b, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(stanzaPath, append(b, '\n'), 0o644); err != nil {
		return err
	}
	return checkStanzas(stanzaPath)
}
