/* SPDX-License-Identifier: CC0-1.0
 * SPDX-FileContributor: Jaxxen & age-plugin-fido2-rk contributors
 */

package main

import "strings"

const alphabet = "qpzry9x8gf2tvdw0s3jn54khce6mua7l"

func polymod(values []byte) uint32 {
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

func bech32(hrp string, data []byte) string {
	lower := strings.ToLower(hrp)
	var acc, n uint
	var v []byte
	for _, b := range data {
		acc = acc<<8 | uint(b)
		n += 8
		for n >= 5 {
			n -= 5
			v = append(v, byte(acc>>n&31))
		}
	}
	if n > 0 {
		v = append(v, byte(acc<<(5-n)&31))
	}
	var exp []byte
	for _, c := range lower {
		exp = append(exp, byte(c)>>5)
	}
	exp = append(exp, 0)
	for _, c := range lower {
		exp = append(exp, byte(c)&31)
	}
	c := polymod(append(append(exp, v...), 0, 0, 0, 0, 0, 0)) ^ 1
	var b strings.Builder
	b.WriteString(lower + "1")
	for _, x := range v {
		b.WriteByte(alphabet[x])
	}
	for i := range 6 {
		b.WriteByte(alphabet[c>>(5*(5-i))&31])
	}
	return strings.ToUpper(b.String())
}
