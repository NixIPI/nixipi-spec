/* SPDX-License-Identifier: CC0-1.0
 * SPDX-FileContributor: Jaxxen & age-plugin-fido2-rk contributors
 */

package mock

import (
	"bufio"
	"crypto/ecdsa"
	"crypto/x509"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
)

type Request struct {
	Op string `json:"op"`

	PIN               *string  `json:"pin,omitempty"`
	NoPIN             bool     `json:"noPin,omitempty"`
	PINRetries        *int     `json:"pinRetries,omitempty"`
	BuiltinUV         *string  `json:"builtinUv,omitempty"`
	UVRetries         *int     `json:"uvRetries,omitempty"`
	AlwaysUV          *bool    `json:"alwaysUv,omitempty"`
	HMACSecretMC      *bool    `json:"hmacSecretMc,omitempty"`
	ReportSlots       *bool    `json:"reportSlots,omitempty"`
	Slots             *int     `json:"slots,omitempty"`
	Versions          []string `json:"versions,omitempty"`
	AAGUID            string   `json:"aaguid,omitempty"`
	Firmware          *uint64  `json:"firmware,omitempty"`
	ForgeAssertionSig *bool    `json:"forgeAssertionSig,omitempty"`
	SkewSecondOutput  *bool    `json:"skewSecondOutput,omitempty"`

	Mode    string `json:"mode,omitempty"`
	Results []bool `json:"results,omitempty"`

	Fmt   string   `json:"fmt,omitempty"`
	Key   []byte   `json:"key,omitempty"`
	Chain [][]byte `json:"chain,omitempty"`

	Credential *CredentialSpec `json:"credential,omitempty"`
}

type CredentialSpec struct {
	ID          []byte `json:"id,omitempty"`
	RPID        string `json:"rpId"`
	UserID      []byte `json:"userId"`
	Name        string `json:"name,omitempty"`
	DisplayName string `json:"displayName,omitempty"`
	CredProtect int    `json:"credProtect"`
	OutputUV    []byte `json:"outputUv,omitempty"`
	OutputUP    []byte `json:"outputUp,omitempty"`
}

type State struct {
	Cancels     int              `json:"cancels"`
	Requests    []byte           `json:"requests"`
	Waiting     bool             `json:"waiting"`
	PINRetries  int              `json:"pinRetries"`
	Credentials []CredentialSpec `json:"credentials"`
}

type Response struct {
	Error string `json:"error,omitempty"`
	State *State `json:"state,omitempty"`
}

func (a *Authenticator) Apply(r Request) (*State, error) {
	switch r.Op {
	case "configure":
		var aaguid []byte
		if r.AAGUID != "" {
			var err error
			if aaguid, err = hex.DecodeString(r.AAGUID); err != nil || len(aaguid) != 16 {
				return nil, errors.New("aaguid: 32 hexadecimal digits")
			}
		}
		a.Configure(func(a *Authenticator) {
			if r.PIN != nil {
				a.PIN = []byte(*r.PIN)
			}
			if r.NoPIN {
				a.PIN = nil
			}
			setInt(&a.PINRetries, r.PINRetries)
			setInt(&a.UVRetries, r.UVRetries)
			setInt(&a.Slots, r.Slots)
			setBool(&a.AlwaysUV, r.AlwaysUV)
			setBool(&a.HMACSecretMC, r.HMACSecretMC)
			setBool(&a.ReportSlots, r.ReportSlots)
			setBool(&a.ForgeAssertionSig, r.ForgeAssertionSig)
			setBool(&a.SkewSecondOutput, r.SkewSecondOutput)
			if r.BuiltinUV != nil {
				switch *r.BuiltinUV {
				case "absent":
					a.BuiltinUV = nil
				default:
					v := *r.BuiltinUV == "enrolled"
					a.BuiltinUV = &v
				}
			}
			if r.Versions != nil {
				a.Versions = r.Versions
			}
			if aaguid != nil {
				copy(a.AAGUID[:], aaguid)
			}
			if r.Firmware != nil {
				a.Firmware = *r.Firmware
			}
		})
	case "touch":
		switch r.Mode {
		case "auto", "hold", "timeout":
			a.SetTouch(r.Mode)
		default:
			return nil, errors.New("touch mode: auto, hold or timeout")
		}
	case "release":
		a.Release()
	case "scans":
		a.QueueScans(r.Results...)
	case "attester":
		att := &Attester{Fmt: r.Fmt, Chain: r.Chain}
		if len(r.Key) > 0 {
			k, err := x509.ParsePKCS8PrivateKey(r.Key)
			if err != nil {
				return nil, err
			}
			ek, isEC := k.(*ecdsa.PrivateKey)
			if !isEC {
				return nil, errors.New("attester key: ECDSA P-256 only")
			}
			att.Key = ek
		}
		if r.Fmt == "" {
			att = nil
		}
		a.Configure(func(a *Authenticator) { a.Attester = att })
	case "credential":
		c := r.Credential
		if c == nil || c.RPID == "" || len(c.UserID) == 0 {
			return nil, errors.New("credential: rpId and userId are required")
		}
		cred := newCredential(c.RPID, User{ID: c.UserID, Name: c.Name, DisplayName: c.DisplayName}, c.CredProtect)
		if len(c.ID) > 0 {
			cred.ID = c.ID
		}
		cred.OutputUV, cred.OutputUP = c.OutputUV, c.OutputUP
		a.AddCredential(cred)
	case "powercycle":
		a.PowerCycle()
	case "state":
	default:
		return nil, fmt.Errorf("unknown op %q", r.Op)
	}
	return a.State(), nil
}

func setInt(dst *int, v *int) {
	if v != nil {
		*dst = *v
	}
}

func setBool(dst *bool, v *bool) {
	if v != nil {
		*dst = *v
	}
}

func (a *Authenticator) State() *State {
	a.mu.Lock()
	defer a.mu.Unlock()
	s := &State{Cancels: a.cancels, Requests: append([]byte{}, a.requests...), Waiting: a.waiting, PINRetries: a.PINRetries, Credentials: []CredentialSpec{}}
	for _, c := range a.creds {
		s.Credentials = append(s.Credentials, CredentialSpec{ID: c.ID, RPID: c.RPID, UserID: c.User.ID, Name: c.User.Name, DisplayName: c.User.DisplayName, CredProtect: c.CredProtect})
	}
	return s
}

func (a *Authenticator) ServeControl(path string) (func(), error) {
	l, err := net.Listen("unix", path)
	if err != nil {
		return nil, err
	}
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			go a.control(c)
		}
	}()
	return func() { _ = l.Close(); _ = os.Remove(path) }, nil
}

func (a *Authenticator) control(c net.Conn) {
	defer func() { _ = c.Close() }()
	in := bufio.NewScanner(c)
	in.Buffer(make([]byte, 1<<20), 1<<20)
	out := json.NewEncoder(c)
	for in.Scan() {
		var r Request
		resp := Response{}
		if err := json.Unmarshal(in.Bytes(), &r); err != nil {
			resp.Error = err.Error()
		} else if s, err := a.Apply(r); err != nil {
			resp.Error = err.Error()
		} else {
			resp.State = s
		}
		if out.Encode(resp) != nil {
			return
		}
	}
}
