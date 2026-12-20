/* SPDX-License-Identifier: CC0-1.0
 * SPDX-FileContributor: Jaxxen & age-plugin-fido2-rk contributors
 */

package main

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"time"

	"github.com/nixipi/nixipi-spec/conformance/age-plugin-fido2-rk/mock"
)

const (
	pin       = "123456"
	plaintext = "conformance plaintext\n"
	rpID      = "age-plugin-fido2-rk"
)

var pinAnswers = map[string]string{"PIN: ": pin, "enter PIN for": pin}

type harness struct {
	release, test string
	vectors       string
	path          string
	tmp           string
	failures      int
}

func main() {
	h := &harness{}
	flag.StringVar(&h.release, "release", "", "the implementation's release binary")
	flag.StringVar(&h.test, "test", "", "the implementation's test build, honoring AGE_FIDO2_RK_MOCK")
	flag.StringVar(&h.vectors, "vectors", "", "testdata/vectors of this suite")
	flag.StringVar(&h.path, "path", os.Getenv("PATH"), "PATH holding age, age-keygen and rage")
	flag.Parse()
	if h.release == "" || h.test == "" || h.vectors == "" {
		fmt.Fprintln(os.Stderr, "usage: age-plugin-fido2-rk-harness -release BIN -test BIN -vectors DIR [-path PATH]")
		os.Exit(2)
	}
	var err error
	if h.tmp, err = os.MkdirTemp("", "apf2rk-harness-"); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer func() { _ = os.RemoveAll(h.tmp) }()
	h.all()
	if h.failures > 0 {
		fmt.Printf("\n%d check(s) failed\n", h.failures)
		os.Exit(1)
	}
	fmt.Println("\nall checks passed")
}

func (h *harness) check(name string, f func() error) {
	if err := f(); err != nil {
		h.failures++
		fmt.Printf("FAIL %s: %v\n", name, err)
		return
	}
	fmt.Printf("ok   %s\n", name)
}

type key struct {
	*mock.Authenticator
	sock string
	stop func()
}

func (h *harness) key() (*key, error) {
	dir, err := os.MkdirTemp(h.tmp, "k")
	if err != nil {
		return nil, err
	}
	a := mock.New()
	a.PIN = []byte(pin)
	a.HMACSecretMC = true
	a.ReportSlots = true
	sock := filepath.Join(dir, "key.sock")
	stop, err := a.Listen(sock)
	if err != nil {
		return nil, err
	}
	return &key{Authenticator: a, sock: sock, stop: stop}, nil
}

type world struct {
	dir string
	env []string
}

func (h *harness) world(k *key, bin string) (*world, error) {
	w := &world{}
	var err error
	if w.dir, err = os.MkdirTemp(h.tmp, "w"); err != nil {
		return nil, err
	}
	binDir := filepath.Join(w.dir, ".bin")
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		return nil, err
	}
	if err := os.Symlink(bin, filepath.Join(binDir, "age-plugin-fido2-rk")); err != nil {
		return nil, err
	}
	w.env = []string{"PATH=" + binDir + ":" + h.path, "AGE_FIDO2_RK_TIMEOUT=10s", "TERM=dumb"}
	if k != nil {
		w.env = append(w.env, "AGE_FIDO2_RK_MOCK="+k.sock)
	}
	for _, v := range []string{"HOME", "TMPDIR", "XDG_CONFIG_HOME", "XDG_CACHE_HOME", "XDG_DATA_HOME", "XDG_STATE_HOME", "XDG_RUNTIME_DIR"} {
		d := filepath.Join(w.dir, strings.ToLower(v))
		if err := os.MkdirAll(d, 0o700); err != nil {
			return nil, err
		}
		w.env = append(w.env, v+"="+d)
	}
	return w, nil
}

func (w *world) plugin(answers map[string]string, args ...string) result {
	return run(w.env, w.dir, answers, "age-plugin-fido2-rk", args...)
}

func (w *world) write(name, content string) string {
	p := filepath.Join(w.dir, name)
	_ = os.WriteFile(p, []byte(content), 0o644)
	return p
}

var recipientRE = regexp.MustCompile(`(?m)^age1fido2-rk1\S+$`)

func (w *world) generate(answers map[string]string, args ...string) (string, error) {
	r := w.plugin(answers, append([]string{"generate"}, args...)...)
	if r.code != 0 {
		return "", fmt.Errorf("generate %v: exit %d\n%s", args, r.code, r.all())
	}
	rec := recipientRE.FindString(r.stdout)
	if rec == "" {
		return "", fmt.Errorf("generate %v printed no recipient", args)
	}
	return rec, nil
}

func (w *world) roundTrip(recipient, identity string, answers map[string]string, client string) (result, error) {
	plain := w.write("plain.txt", plaintext)
	enc := filepath.Join(w.dir, "plain.age")
	_ = os.Remove(enc)
	r := run(w.env, w.dir, answers, client, "-r", recipient, "-o", enc, plain)
	if r.code != 0 {
		return r, fmt.Errorf("%s encrypt: exit %d\n%s", client, r.code, r.all())
	}
	args := []string{"-d", "-j", "fido2-rk", enc}
	if identity != "" {
		args = []string{"-d", "-i", w.write("identity.txt", identity+"\n"), enc}
	}
	r = run(w.env, w.dir, answers, client, args...)
	if r.code != 0 || r.stdout != plaintext {
		return r, fmt.Errorf("%s decrypt: exit %d, output %q\n%s%s", client, r.code, r.stdout, r.stderr, r.tty)
	}
	return r, nil
}

func userID(flags byte, n int) []byte {
	b := []byte{1, flags}
	b = append(b, bytes.Repeat([]byte{byte(n)}, 14)...)
	b = binary.BigEndian.AppendUint16(b, 20744)
	set := ""
	if flags&0x08 != 0 {
		set += "macOS+"
	}
	if flags&0x04 != 0 {
		set += "Windows+"
	}
	return append(b, set+"Linux"...)
}

func credProtect(flags byte) int {
	if flags&0x01 != 0 {
		return 3
	}
	return 1
}

func (h *harness) load(name string, v any) error {
	b, err := os.ReadFile(filepath.Join(h.vectors, name))
	if err != nil {
		return err
	}
	return json.Unmarshal(b, v)
}

type derivation struct {
	Flags, HMACOutput, Recipient, NativeRecipient string
}

func decodeHex(s string) []byte {
	b, _ := hex.DecodeString(s)
	return b
}

func seed(k *key, flags byte, n int, out []byte, name string) {
	_, _ = k.Apply(mock.Request{Op: "credential", Credential: &mock.CredentialSpec{RPID: rpID, UserID: userID(flags, n), Name: name, DisplayName: name, CredProtect: credProtect(flags), OutputUV: out, OutputUP: out}})
}

func (h *harness) all() {
	h.check("the release build ignores AGE_FIDO2_RK_MOCK", h.releaseIgnoresMock)
	h.check("vectors: recipients rederives every vector's recipient", h.vectorRecipients)
	h.check("vectors: pinned-identities encodes every credential", h.vectorPinned)
	h.check("vectors: mlkem1024p384 stanzas unwrap over the plugin protocol", h.vectorStanzas)
	h.check("vectors: symmetric stanzas unwrap over the plugin protocol", h.vectorSymmetric)
	h.check("vectors: identity constants", h.vectorIdentity)
	h.check("end to end: every kind through age", func() error { return h.endToEnd("age") })
	if lookPath("rage", []string{"PATH=" + h.path}) != "rage" {
		h.check("end to end: every kind through rage", func() error { return h.endToEnd("rage") })
	}
	h.check("a touch-only file never asks for the PIN", h.touchOnly)
	h.check("a wrong PIN is reported and the second one used", h.wrongPIN)
	h.check("a relay is detected at generate and the credential deleted", h.relay)
	h.check("attestation none is refused and the credential deleted", h.attestationNone)
	h.check("a forged assertion signature is refused at symmetric encryption", h.forged)
	h.check("an altered pinned identity is refused", h.alteredPinned)
	h.check("a credential with a reserved platform bit is foreign", h.foreign)
	h.check("no persistence and no leaks: the canary run", h.canary)
	h.check("-o refuses an existing file without --force", h.output)
	h.check("Ctrl+C at the touch sends CTAPHID_CANCEL", h.ctrlC)
	h.check("SIGTERM always cancels", h.sigterm)
	h.check("a parent-death signal while the parent lives is ignored", h.sigusr1)
	h.check("ptrace is refused while the plugin waits", h.ptrace)
}

func (h *harness) releaseIgnoresMock() error {
	k, err := h.key()
	if err != nil {
		return err
	}
	defer k.stop()
	w, err := h.world(k, h.release)
	if err != nil {
		return err
	}
	w.env = append(w.env, "FIDO2_TOKEN=/nonexistent/hidraw-conformance")
	r := w.plugin(nil, "devices")
	if r.code < 0 || !strings.Contains(r.all(), "/nonexistent/hidraw-conformance") {
		return fmt.Errorf("the release build did not try FIDO2_TOKEN: exit %d\n%s", r.code, r.all())
	}
	if strings.Contains(r.all(), "mock authenticator") || len(k.Requests()) != 0 {
		return fmt.Errorf("the release build reached the mock:\n%s", r.all())
	}
	return nil
}

func (h *harness) seededWorld(cases []derivation) (*key, *world, error) {
	k, err := h.key()
	if err != nil {
		return nil, nil, err
	}
	w, err := h.world(k, h.test)
	if err != nil {
		k.stop()
		return nil, nil, err
	}
	for i, c := range cases {
		f := decodeHex(c.Flags)[0]
		seed(k, f, i, decodeHex(c.HMACOutput), fmt.Sprintf("v%d", i))
	}
	return k, w, nil
}

func (h *harness) vectorRecipients() error {
	var cases []derivation
	if err := h.load("derivations.json", &cases); err != nil {
		return err
	}
	k, w, err := h.seededWorld(cases)
	if err != nil {
		return err
	}
	defer k.stop()
	r := w.plugin(pinAnswers, "recipients")
	if r.code != 0 {
		return fmt.Errorf("recipients: exit %d\n%s", r.code, r.all())
	}
	for i, c := range cases {
		if !strings.Contains(r.stdout, "  "+c.Recipient+"\n") {
			return fmt.Errorf("case %d (flags %s): recipient not rederived", i, c.Flags)
		}
	}
	r = w.plugin(pinAnswers, "recipients", "--native")
	for i, c := range cases {
		if c.NativeRecipient != "" && !strings.Contains(r.stdout, "  "+c.NativeRecipient+"\n") {
			return fmt.Errorf("case %d (flags %s): native recipient not rederived", i, c.Flags)
		}
	}
	return nil
}

func (h *harness) vectorPinned() error {
	var cases []derivation
	if err := h.load("derivations.json", &cases); err != nil {
		return err
	}
	k, w, err := h.seededWorld(cases)
	if err != nil {
		return err
	}
	defer k.stop()
	r := w.plugin(pinAnswers, "pinned-identities")
	if r.code != 0 {
		return fmt.Errorf("pinned-identities: exit %d\n%s", r.code, r.all())
	}
	for _, c := range k.Credentials() {
		flags := c.User.ID[1]
		kind := byte(2)
		if flags&0x01 != 0 && (flags&0x30 == 0x10 || flags&0x30 == 0x20) {
			kind = 3
		}
		want := encodeIdentity(append([]byte{1, kind, flags}, c.ID...))
		if !strings.Contains(r.stdout, want) {
			return fmt.Errorf("no pinned identity of kind %02x for flags %02x", kind, flags)
		}
	}
	return nil
}

func encodeIdentity(data []byte) string {
	return bech32("AGE-PLUGIN-FIDO2-RK-", data)
}

type stanzaCase struct {
	Flags, HMACOutput, FileKey, Type, Body string
	Args                                   []string
}

func (h *harness) unwrapCases(file string) error {
	var cases []stanzaCase
	if err := h.load(file, &cases); err != nil {
		return err
	}
	for i, c := range cases {
		k, err := h.key()
		if err != nil {
			return err
		}
		f := decodeHex(c.Flags)[0]
		seed(k, f, i, decodeHex(c.HMACOutput), "v")
		w, err := h.world(k, h.test)
		if err != nil {
			k.stop()
			return err
		}
		body, _ := base64.RawStdEncoding.DecodeString(c.Body)
		ex, err := pluginSession(h.test, w.env, "identity-v1", []func(io.Writer) error{
			func(wr io.Writer) error {
				return writeStanza(wr, "add-identity", []string{"AGE-PLUGIN-FIDO2-RK-1PE25CT"}, nil)
			},
			func(wr io.Writer) error {
				return writeStanza(wr, "recipient-stanza", append([]string{"0", c.Type}, c.Args...), body)
			},
		}, pin)
		k.stop()
		if err != nil {
			return fmt.Errorf("case %d: %v", i, err)
		}
		if got := hex.EncodeToString(ex.fileKeys["0"]); got != c.FileKey {
			return fmt.Errorf("case %d (flags %s): file key %q, want %s (messages %q, errors %q)", i, c.Flags, got, c.FileKey, ex.messages, ex.errors)
		}
	}
	return nil
}

func (h *harness) vectorStanzas() error   { return h.unwrapCases("stanzas.json") }
func (h *harness) vectorSymmetric() error { return h.unwrapCases("symmetric.json") }

func (h *harness) vectorIdentity() error {
	var ids struct{ Empty, NativeOptIn string }
	if err := h.load("identities.json", &ids); err != nil {
		return err
	}
	w, err := h.world(nil, h.release)
	if err != nil {
		return err
	}
	if r := w.plugin(nil, "identity"); strings.TrimSpace(r.stdout) != ids.Empty {
		return fmt.Errorf("identity printed %q", r.stdout)
	}
	if r := w.plugin(nil, "identity", "--native"); strings.TrimSpace(r.stdout) != ids.NativeOptIn {
		return fmt.Errorf("identity --native printed %q", r.stdout)
	}
	return nil
}

func (h *harness) endToEnd(client string) error {
	k, err := h.key()
	if err != nil {
		return err
	}
	defer k.stop()
	w, err := h.world(k, h.test)
	if err != nil {
		return err
	}
	yes := map[string]string{"PIN: ": pin, "enter PIN for": pin, "[y/N]": "y"}
	for _, args := range [][]string{
		{"--name", "pq1024"},
		{"--name", "pq768", "--kem", "mlkem768x25519"},
		{"--name", "x25519", "--kem", "x25519"},
		{"--name", "touch", "--kem", "x25519", "--no-uv"},
		{"--name", "vault", "--symmetric"},
	} {
		rec, err := w.generate(yes, append(args, "--no-attestation")...)
		if err != nil {
			return err
		}
		if _, err := w.roundTrip(rec, "", yes, client); err != nil {
			return fmt.Errorf("%s: %w", args[1], err)
		}
	}
	r := w.plugin(pinAnswers, "recipients", "--native")
	native := regexp.MustCompile(`age1pq1\S+`).FindString(r.stdout)
	if native == "" {
		return errors.New("no native recipient for pq768")
	}
	if _, err := w.roundTrip(native, "AGE-PLUGIN-FIDO2-RK-1QYQSGJ26WG", yes, client); err != nil {
		return fmt.Errorf("native: %w", err)
	}
	return nil
}

func (h *harness) touchOnly() error {
	k, err := h.key()
	if err != nil {
		return err
	}
	defer k.stop()
	w, err := h.world(k, h.test)
	if err != nil {
		return err
	}
	rec, err := w.generate(map[string]string{"PIN: ": pin, "[y/N]": "y"}, "--name", "touch", "--kem", "x25519", "--no-uv", "--no-attestation")
	if err != nil {
		return err
	}
	r, err := w.roundTrip(rec, "", nil, "age")
	if err != nil {
		return err
	}
	if strings.Contains(r.tty, "PIN") {
		return fmt.Errorf("a touch-only file asked for the PIN:\n%s", r.tty)
	}
	return nil
}

func (h *harness) wrongPIN() error {
	k, err := h.key()
	if err != nil {
		return err
	}
	defer k.stop()
	w, err := h.world(k, h.test)
	if err != nil {
		return err
	}
	r := w.plugin(map[string]string{"PIN: ": "000000\n" + pin}, "generate", "--name", "laptop", "--no-attestation")
	if r.code != 0 || !strings.Contains(r.all(), "wrong PIN (7 tries left)") {
		return fmt.Errorf("exit %d\n%s", r.code, r.all())
	}
	return nil
}

func (h *harness) relay() error {
	k, err := h.key()
	if err != nil {
		return err
	}
	defer k.stop()
	k.SkewSecondOutput = true
	w, err := h.world(k, h.test)
	if err != nil {
		return err
	}
	r := w.plugin(pinAnswers, "generate", "--name", "relay", "--no-attestation")
	if r.code != 1 || !strings.Contains(r.stderr, "possible relay") || len(k.Credentials()) != 0 {
		return fmt.Errorf("exit %d, %d credentials left\n%s", r.code, len(k.Credentials()), r.all())
	}
	return nil
}

func (h *harness) attestationNone() error {
	k, err := h.key()
	if err != nil {
		return err
	}
	defer k.stop()
	w, err := h.world(k, h.test)
	if err != nil {
		return err
	}
	r := w.plugin(pinAnswers, "generate", "--name", "plain")
	if r.code != 1 || !strings.Contains(r.stderr, "attestation failed") || len(k.Credentials()) != 0 {
		return fmt.Errorf("exit %d, %d credentials left\n%s", r.code, len(k.Credentials()), r.all())
	}
	return nil
}

func (h *harness) forged() error {
	k, err := h.key()
	if err != nil {
		return err
	}
	defer k.stop()
	w, err := h.world(k, h.test)
	if err != nil {
		return err
	}
	rec, err := w.generate(pinAnswers, "--name", "vault", "--symmetric", "--no-attestation")
	if err != nil {
		return err
	}
	k.Configure(func(a *mock.Authenticator) { a.ForgeAssertionSig = true })
	r := run(w.env, w.dir, pinAnswers, "age", "-r", rec, "-o", filepath.Join(w.dir, "x.age"), w.write("x.txt", "x"))
	if r.code == 0 || !strings.Contains(r.all(), "rogue device") {
		return fmt.Errorf("exit %d\n%s", r.code, r.all())
	}
	return nil
}

func (h *harness) alteredPinned() error {
	k, err := h.key()
	if err != nil {
		return err
	}
	defer k.stop()
	w, err := h.world(k, h.test)
	if err != nil {
		return err
	}
	rec, err := w.generate(pinAnswers, "--name", "laptop", "--no-attestation")
	if err != nil {
		return err
	}
	c := k.Credentials()[0]
	altered := bech32("AGE-PLUGIN-FIDO2-RK-", append([]byte{1, 2, c.User.ID[1] ^ 0x02}, c.ID...))
	enc := filepath.Join(w.dir, "p.age")
	if r := run(w.env, w.dir, nil, "age", "-r", rec, "-o", enc, w.write("p.txt", plaintext)); r.code != 0 {
		return fmt.Errorf("encrypt: %s", r.all())
	}
	r := run(w.env, w.dir, pinAnswers, "age", "-d", "-i", w.write("id.txt", altered+"\n"), enc)
	if r.code == 0 || !strings.Contains(r.all(), "altered") {
		return fmt.Errorf("exit %d\n%s", r.code, r.all())
	}
	return nil
}

func (h *harness) foreign() error {
	k, err := h.key()
	if err != nil {
		return err
	}
	defer k.stop()
	seed(k, 0x07, 1, bytes.Repeat([]byte{1}, 32), "windows")
	w, err := h.world(k, h.test)
	if err != nil {
		return err
	}
	r := w.plugin(pinAnswers, "list")
	if r.code != 0 || !strings.Contains(r.all(), "foreign credential") {
		return fmt.Errorf("exit %d\n%s", r.code, r.all())
	}
	return nil
}

func (h *harness) canary() error {
	k, err := h.key()
	if err != nil {
		return err
	}
	defer k.stop()
	canary := bytes.Repeat([]byte("CANARY!!"), 4)
	canaryPIN := "86420975"
	k.Configure(func(a *mock.Authenticator) { a.PIN = []byte(canaryPIN) })
	w, err := h.world(k, h.test)
	if err != nil {
		return err
	}
	answers := map[string]string{"PIN: ": canaryPIN, "enter PIN for": canaryPIN, "[y/N]": "y"}
	seed(k, 0x01, 1, canary, "canary")
	var transcript strings.Builder
	for _, args := range [][]string{{"recipients"}, {"pinned-identities"}, {"list"}, {"recipients", "-o", "out.txt"}} {
		r := w.plugin(answers, args...)
		if r.code != 0 {
			return fmt.Errorf("%v: exit %d\n%s", args, r.code, r.all())
		}
		transcript.WriteString(r.all())
	}
	rec := recipientRE.FindString(transcript.String())
	if rec == "" {
		r := w.plugin(answers, "recipients")
		rec = regexp.MustCompile(`age1fido2-rk1\S+`).FindString(r.stdout)
	}
	if rec != "" {
		enc := filepath.Join(w.dir, "c.age")
		r := run(w.env, w.dir, answers, "age", "-r", rec, "-o", enc, w.write("c.txt", plaintext))
		transcript.WriteString(r.all())
		r = run(w.env, w.dir, answers, "age", "-d", "-j", "fido2-rk", enc)
		transcript.WriteString(r.all())
	}
	out, _ := os.ReadFile(filepath.Join(w.dir, "out.txt"))
	transcript.Write(out)
	for _, v := range []string{"home", "tmpdir", "xdg_config_home", "xdg_cache_home", "xdg_data_home", "xdg_state_home", "xdg_runtime_dir"} {
		entries, _ := os.ReadDir(filepath.Join(w.dir, v))
		if len(entries) != 0 {
			return fmt.Errorf("%s is not empty after the run: %v", v, entries)
		}
	}
	text := transcript.String()
	for _, form := range []string{string(canary), hex.EncodeToString(canary), base64.StdEncoding.EncodeToString(canary), base64.RawStdEncoding.EncodeToString(canary), canaryPIN} {
		if strings.Contains(text, form) {
			return fmt.Errorf("the canary appears in the output")
		}
	}
	return nil
}

func (h *harness) output() error {
	w, err := h.world(nil, h.release)
	if err != nil {
		return err
	}
	p := w.write("exists.txt", "keep")
	if r := w.plugin(nil, "identity", "-o", p); r.code == 0 {
		return errors.New("an existing file was accepted without --force")
	}
	if b, _ := os.ReadFile(p); string(b) != "keep" {
		return errors.New("the existing file was changed")
	}
	if r := w.plugin(nil, "identity", "-o", p, "--force"); r.code != 0 {
		return fmt.Errorf("--force: exit %d", r.code)
	}
	if b, _ := os.ReadFile(p); string(b) != "AGE-PLUGIN-FIDO2-RK-1PE25CT\n" {
		return fmt.Errorf("-o wrote %q", b)
	}
	return nil
}

func waitFor(cond func() bool) bool {
	deadline := time.Now().Add(15 * time.Second)
	for !cond() {
		if time.Now().After(deadline) {
			return false
		}
		time.Sleep(20 * time.Millisecond)
	}
	return true
}

func (h *harness) holdingGenerate() (*key, *session, error) {
	k, err := h.key()
	if err != nil {
		return nil, nil, err
	}
	w, err := h.world(k, h.test)
	if err != nil {
		k.stop()
		return nil, nil, err
	}
	k.SetTouch("hold")
	s, err := start(w.env, w.dir, pinAnswers, "age-plugin-fido2-rk", "generate", "--name", "held", "--no-attestation")
	if err != nil {
		k.stop()
		return nil, nil, err
	}
	if !waitFor(k.Waiting) {
		_ = syscall.Kill(-s.cmd.Process.Pid, syscall.SIGKILL)
		r := s.wait(time.Second)
		k.stop()
		return nil, nil, fmt.Errorf("the plugin never reached the touch:\n%s", r.all())
	}
	return k, s, nil
}

func (h *harness) ctrlC() error {
	k, err := h.key()
	if err != nil {
		return err
	}
	defer k.stop()
	w, err := h.world(k, h.test)
	if err != nil {
		return err
	}
	rec, err := w.generate(pinAnswers, "--name", "laptop", "--no-attestation")
	if err != nil {
		return err
	}
	enc := filepath.Join(w.dir, "c.age")
	if r := run(w.env, w.dir, nil, "age", "-r", rec, "-o", enc, w.write("c.txt", plaintext)); r.code != 0 {
		return fmt.Errorf("encrypt: %s", r.all())
	}
	k.SetTouch("hold")
	s, err := start(w.env, w.dir, pinAnswers, "age", "-d", "-j", "fido2-rk", enc)
	if err != nil {
		return err
	}
	if !waitFor(k.Waiting) {
		_ = syscall.Kill(-s.cmd.Process.Pid, syscall.SIGKILL)
		return fmt.Errorf("the plugin never reached the touch:\n%s", s.wait(time.Second).all())
	}
	_ = syscall.Kill(-s.cmd.Process.Pid, syscall.SIGINT)
	s.wait(10 * time.Second)
	if !waitFor(func() bool { return k.Cancels() > 0 }) {
		return errors.New("no CTAPHID_CANCEL after Ctrl+C")
	}
	return nil
}

func (h *harness) sigterm() error {
	k, s, err := h.holdingGenerate()
	if err != nil {
		return err
	}
	defer k.stop()
	_ = s.cmd.Process.Signal(syscall.SIGTERM)
	r := s.wait(10 * time.Second)
	if r.code != 130 || !waitFor(func() bool { return k.Cancels() > 0 }) {
		return fmt.Errorf("exit %d, %d cancels\n%s", r.code, k.Cancels(), r.all())
	}
	return nil
}

func (h *harness) sigusr1() error {
	k, s, err := h.holdingGenerate()
	if err != nil {
		return err
	}
	defer k.stop()
	_ = s.cmd.Process.Signal(syscall.SIGUSR1)
	time.Sleep(300 * time.Millisecond)
	if !k.Waiting() || k.Cancels() != 0 {
		_ = s.cmd.Process.Kill()
		s.wait(time.Second)
		return errors.New("a parent-death signal canceled a plugin whose parent lives")
	}
	k.Release()
	r := s.wait(10 * time.Second)
	if r.code != 0 {
		return fmt.Errorf("after the ignored signal, generate exited %d\n%s", r.code, r.all())
	}
	return nil
}

func (h *harness) ptrace() error {
	k, s, err := h.holdingGenerate()
	if err != nil {
		return err
	}
	defer k.stop()
	defer func() {
		_ = syscall.Kill(-s.cmd.Process.Pid, syscall.SIGKILL)
		s.wait(time.Second)
	}()
	err = syscall.PtraceAttach(s.cmd.Process.Pid)
	if err == nil {
		_ = syscall.PtraceDetach(s.cmd.Process.Pid)
		return errors.New("ptrace attached to the waiting plugin")
	}
	return nil
}
