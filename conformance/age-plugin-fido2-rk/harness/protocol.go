/* SPDX-License-Identifier: CC0-1.0
 * SPDX-FileContributor: Jaxxen & age-plugin-fido2-rk contributors
 */

package main

import (
	"bufio"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"strings"
)

type stanza struct {
	typ  string
	args []string
	body []byte
}

var raw = base64.RawStdEncoding

func writeStanza(w io.Writer, typ string, args []string, body []byte) error {
	line := "-> " + strings.Join(append([]string{typ}, args...), " ") + "\n"
	enc := raw.EncodeToString(body)
	for len(enc) >= 64 {
		line += enc[:64] + "\n"
		enc = enc[64:]
	}
	line += enc + "\n"
	_, err := io.WriteString(w, line)
	return err
}

func readStanza(r *bufio.Reader) (*stanza, error) {
	line, err := r.ReadString('\n')
	if err != nil {
		return nil, err
	}
	if !strings.HasPrefix(line, "-> ") {
		return nil, fmt.Errorf("protocol: unexpected line %q", line)
	}
	f := strings.Fields(strings.TrimPrefix(strings.TrimSuffix(line, "\n"), "-> "))
	if len(f) == 0 {
		return nil, errors.New("protocol: empty stanza")
	}
	s := &stanza{typ: f[0], args: f[1:]}
	var b64 string
	for {
		l, err := r.ReadString('\n')
		if err != nil {
			return nil, err
		}
		l = strings.TrimSuffix(l, "\n")
		b64 += l
		if len(l) < 64 {
			break
		}
	}
	if s.body, err = raw.DecodeString(b64); err != nil {
		return nil, err
	}
	return s, nil
}

type exchange struct {
	fileKeys map[string][]byte
	stanzas  []*stanza
	labels   []string
	messages []string
	errors   []string
}

func pluginSession(bin string, env []string, phase string, first []func(io.Writer) error, pin string) (*exchange, error) {
	cmd := exec.Command(bin, "--age-plugin="+phase)
	cmd.Env = env
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	defer func() { _ = cmd.Wait() }()
	for _, f := range first {
		if err := f(stdin); err != nil {
			return nil, err
		}
	}
	if err := writeStanza(stdin, "done", nil, nil); err != nil {
		return nil, err
	}
	ex := &exchange{fileKeys: map[string][]byte{}}
	r := bufio.NewReader(stdout)
	ok := func() error { return writeStanza(stdin, "ok", nil, nil) }
	for {
		s, err := readStanza(r)
		if err != nil {
			return ex, err
		}
		switch s.typ {
		case "msg":
			ex.messages = append(ex.messages, string(s.body))
			if err := ok(); err != nil {
				return ex, err
			}
		case "request-secret", "request-public":
			if err := writeStanza(stdin, "ok", nil, []byte(pin)); err != nil {
				return ex, err
			}
		case "confirm":
			if err := writeStanza(stdin, "ok", []string{"yes"}, nil); err != nil {
				return ex, err
			}
		case "file-key":
			if len(s.args) > 0 {
				ex.fileKeys[s.args[0]] = s.body
			}
			if err := ok(); err != nil {
				return ex, err
			}
		case "recipient-stanza":
			if len(s.args) >= 2 {
				ex.stanzas = append(ex.stanzas, &stanza{typ: s.args[1], args: s.args[2:], body: s.body})
			}
			if err := ok(); err != nil {
				return ex, err
			}
		case "labels":
			ex.labels = s.args
			if err := ok(); err != nil {
				return ex, err
			}
		case "error":
			ex.errors = append(ex.errors, string(s.body))
			if err := ok(); err != nil {
				return ex, err
			}
		case "done":
			_ = stdin.Close()
			return ex, nil
		default:
			if err := writeStanza(stdin, "unsupported", nil, nil); err != nil {
				return ex, err
			}
		}
	}
}
