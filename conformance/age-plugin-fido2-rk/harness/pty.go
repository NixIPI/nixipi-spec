/* SPDX-License-Identifier: CC0-1.0
 * SPDX-FileContributor: Jaxxen & age-plugin-fido2-rk contributors
 */

package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

func ioctl(fd uintptr, req uintptr, arg uintptr) error {
	if _, _, e := syscall.Syscall(syscall.SYS_IOCTL, fd, req, arg); e != 0 {
		return e
	}
	return nil
}

func openPTY() (*os.File, *os.File, error) {
	m, err := os.OpenFile("/dev/ptmx", os.O_RDWR|syscall.O_NOCTTY, 0)
	if err != nil {
		return nil, nil, err
	}
	unlock := 0
	if err := ioctl(m.Fd(), syscall.TIOCSPTLCK, uintptr(unsafe.Pointer(&unlock))); err != nil {
		_ = m.Close()
		return nil, nil, err
	}
	var n uint32
	if err := ioctl(m.Fd(), syscall.TIOCGPTN, uintptr(unsafe.Pointer(&n))); err != nil {
		_ = m.Close()
		return nil, nil, err
	}
	s, err := os.OpenFile(fmt.Sprintf("/dev/pts/%d", n), os.O_RDWR|syscall.O_NOCTTY, 0)
	if err != nil {
		_ = m.Close()
		return nil, nil, err
	}
	return m, s, nil
}

type result struct {
	stdout, stderr, tty string
	code                int
}

func (r result) all() string { return r.stdout + r.stderr + r.tty }

type session struct {
	cmd    *exec.Cmd
	master *os.File
	mu     sync.Mutex
	tty    bytes.Buffer
	stdout bytes.Buffer
	stderr bytes.Buffer
	done   chan struct{}
}

func start(env []string, dir string, answers map[string]string, name string, args ...string) (*session, error) {
	m, s, err := openPTY()
	if err != nil {
		return nil, err
	}
	cmd := exec.Command(lookPath(name, env), args...)
	cmd.Env, cmd.Dir = env, dir
	sess := &session{cmd: cmd, master: m, done: make(chan struct{})}
	cmd.Stdout, cmd.Stderr = &sess.stdout, &sess.stderr
	cmd.ExtraFiles = []*os.File{s}
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true, Setctty: true, Ctty: 3}
	if err := cmd.Start(); err != nil {
		_ = m.Close()
		_ = s.Close()
		return nil, err
	}
	_ = s.Close()
	go func() {
		defer close(sess.done)
		buf := make([]byte, 4096)
		answered := map[string]int{}
		for {
			n, err := m.Read(buf)
			if n > 0 {
				sess.mu.Lock()
				sess.tty.Write(buf[:n])
				seen := sess.tty.String()
				sess.mu.Unlock()
				for prompt, answer := range answers {
					if c := strings.Count(seen, prompt); c > answered[prompt] {
						seq := strings.Split(answer, "\n")
						a := seq[min(answered[prompt], len(seq)-1)]
						answered[prompt] = c
						_, _ = m.Write([]byte(a + "\r"))
					}
				}
			}
			if err != nil {
				return
			}
		}
	}()
	return sess, nil
}

func (s *session) wait(timeout time.Duration) result {
	done := make(chan error, 1)
	go func() { done <- s.cmd.Wait() }()
	var err error
	select {
	case err = <-done:
	case <-time.After(timeout):
		_ = syscall.Kill(-s.cmd.Process.Pid, syscall.SIGKILL)
		err = <-done
	}
	_ = s.master.Close()
	<-s.done
	code := 0
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		code = ee.ExitCode()
	} else if err != nil {
		code = -1
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return result{stdout: s.stdout.String(), stderr: s.stderr.String(), tty: s.tty.String(), code: code}
}

func run(env []string, dir string, answers map[string]string, name string, args ...string) result {
	s, err := start(env, dir, answers, name, args...)
	if err != nil {
		return result{stderr: err.Error(), code: -1}
	}
	return s.wait(60 * time.Second)
}

func lookPath(name string, env []string) string {
	if strings.Contains(name, "/") {
		return name
	}
	for _, e := range env {
		if p, ok := strings.CutPrefix(e, "PATH="); ok {
			for _, dir := range strings.Split(p, ":") {
				full := dir + "/" + name
				if st, err := os.Stat(full); err == nil && !st.IsDir() && st.Mode()&0o111 != 0 {
					return full
				}
			}
		}
	}
	return name
}
