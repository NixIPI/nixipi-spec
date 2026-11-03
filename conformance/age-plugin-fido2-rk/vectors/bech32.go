/* SPDX-License-Identifier: CC0-1.0
 * SPDX-FileContributor: Jaxxen & age-plugin-fido2-rk contributors
 */

package main

import (
	"errors"
	"strings"
)

const alphabet = "qpzry9x8gf2tvdw0s3jn54khce6mua7l"

func checksum(values []byte) uint32 {
	gen := []uint32{0x3b6a57b2, 0x26508e6d, 0x1ea119fa, 0x3d4233dd, 0x2a1462b3}
	c := uint32(1)
	for _, v := range values {
		b := c >> 25
		c = (c&0x1ffffff)<<5 ^ uint32(v)
		for i := range 5 {
			if b>>i&1 == 1 {
				c ^= gen[i]
			}
		}
	}
	return c
}

func expandHRP(hrp string) []byte {
	var out []byte
	for _, c := range hrp {
		out = append(out, byte(c)>>5)
	}
	out = append(out, 0)
	for _, c := range hrp {
		out = append(out, byte(c)&31)
	}
	return out
}

func regroup(data []byte, from, to uint, pad bool) ([]byte, error) {
	var acc, n uint
	var out []byte
	for _, b := range data {
		acc = acc<<from | uint(b)
		n += from
		for n >= to {
			n -= to
			out = append(out, byte(acc>>n&(1<<to-1)))
		}
	}
	if pad && n > 0 {
		out = append(out, byte(acc<<(to-n)&(1<<to-1)))
	} else if !pad && (n >= from || acc<<(to-n)&(1<<to-1) != 0) {
		return nil, errors.New("bech32 padding")
	}
	return out, nil
}

func encodeBech32(hrp string, data []byte) string {
	lower := strings.ToLower(hrp)
	v, _ := regroup(data, 8, 5, true)
	c := checksum(append(append(expandHRP(lower), v...), 0, 0, 0, 0, 0, 0)) ^ 1
	var b strings.Builder
	b.WriteString(lower + "1")
	for _, x := range v {
		b.WriteByte(alphabet[x])
	}
	for i := range 6 {
		b.WriteByte(alphabet[c>>(5*(5-i))&31])
	}
	if hrp == strings.ToUpper(hrp) {
		return strings.ToUpper(b.String())
	}
	return b.String()
}

func decodeBech32(s string) (string, []byte, error) {
	s = strings.ToLower(s)
	i := strings.LastIndexByte(s, '1')
	if i < 1 || i+7 > len(s) {
		return "", nil, errors.New("bech32 separator")
	}
	var v []byte
	for _, c := range s[i+1:] {
		x := strings.IndexRune(alphabet, c)
		if x < 0 {
			return "", nil, errors.New("bech32 character")
		}
		v = append(v, byte(x))
	}
	if checksum(append(expandHRP(s[:i]), v...)) != 1 {
		return "", nil, errors.New("bech32 checksum")
	}
	data, err := regroup(v[:len(v)-6], 5, 8, false)
	return s[:i], data, err
}
