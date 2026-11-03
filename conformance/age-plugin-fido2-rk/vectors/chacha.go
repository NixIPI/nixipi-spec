/* SPDX-License-Identifier: CC0-1.0
 * SPDX-FileContributor: Jaxxen & age-plugin-fido2-rk contributors
 */

package main

import (
	"crypto/subtle"
	"encoding/binary"
	"errors"
	"math/big"
	"math/bits"
)

func quarter(s *[16]uint32, a, b, c, d int) {
	s[a] += s[b]
	s[d] = bits.RotateLeft32(s[d]^s[a], 16)
	s[c] += s[d]
	s[b] = bits.RotateLeft32(s[b]^s[c], 12)
	s[a] += s[b]
	s[d] = bits.RotateLeft32(s[d]^s[a], 8)
	s[c] += s[d]
	s[b] = bits.RotateLeft32(s[b]^s[c], 7)
}

func chachaBlock(key []byte, counter uint32, nonce []byte) [64]byte {
	var s [16]uint32
	s[0], s[1], s[2], s[3] = 0x61707865, 0x3320646e, 0x79622d32, 0x6b206574
	for i := range 8 {
		s[4+i] = binary.LittleEndian.Uint32(key[4*i:])
	}
	s[12] = counter
	for i := range 3 {
		s[13+i] = binary.LittleEndian.Uint32(nonce[4*i:])
	}
	w := s
	for range 10 {
		quarter(&w, 0, 4, 8, 12)
		quarter(&w, 1, 5, 9, 13)
		quarter(&w, 2, 6, 10, 14)
		quarter(&w, 3, 7, 11, 15)
		quarter(&w, 0, 5, 10, 15)
		quarter(&w, 1, 6, 11, 12)
		quarter(&w, 2, 7, 8, 13)
		quarter(&w, 3, 4, 9, 14)
	}
	var out [64]byte
	for i := range 16 {
		binary.LittleEndian.PutUint32(out[4*i:], w[i]+s[i])
	}
	return out
}

func chachaXOR(key, nonce []byte, counter uint32, in []byte) []byte {
	out := make([]byte, len(in))
	for i := 0; i < len(in); i += 64 {
		ks := chachaBlock(key, counter, nonce)
		counter++
		for j := i; j < min(i+64, len(in)); j++ {
			out[j] = in[j] ^ ks[j-i]
		}
	}
	return out
}

func poly1305(key, msg []byte) []byte {
	rb := append([]byte(nil), key[:16]...)
	for _, i := range []int{3, 7, 11, 15} {
		rb[i] &= 15
	}
	for _, i := range []int{4, 8, 12} {
		rb[i] &= 252
	}
	r := leInt(rb)
	sNum := leInt(key[16:32])
	p := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 130), big.NewInt(5))
	acc := new(big.Int)
	for i := 0; i < len(msg); i += 16 {
		block := append(append([]byte(nil), msg[i:min(i+16, len(msg))]...), 1)
		acc.Add(acc, leInt(block))
		acc.Mul(acc, r)
		acc.Mod(acc, p)
	}
	acc.Add(acc, sNum)
	out := make([]byte, 16)
	b := acc.Bytes()
	for i := 0; i < 16 && i < len(b); i++ {
		out[i] = b[len(b)-1-i]
	}
	return out
}

func leInt(b []byte) *big.Int {
	be := make([]byte, len(b))
	for i := range b {
		be[len(b)-1-i] = b[i]
	}
	return new(big.Int).SetBytes(be)
}

func pad16(b []byte) []byte {
	if len(b)%16 == 0 {
		return b
	}
	return append(b, make([]byte, 16-len(b)%16)...)
}

func macData(aad, ct []byte) []byte {
	m := append(pad16(append([]byte(nil), aad...)), pad16(append([]byte(nil), ct...))...)
	m = binary.LittleEndian.AppendUint64(m, uint64(len(aad)))
	return binary.LittleEndian.AppendUint64(m, uint64(len(ct)))
}

func sealChaCha(key, nonce, plaintext, aad []byte) []byte {
	block := chachaBlock(key, 0, nonce)
	ct := chachaXOR(key, nonce, 1, plaintext)
	return append(ct, poly1305(block[:32], macData(aad, ct))...)
}

func openChaCha(key, nonce, sealed, aad []byte) ([]byte, error) {
	if len(sealed) < 16 {
		return nil, errors.New("short")
	}
	ct, tag := sealed[:len(sealed)-16], sealed[len(sealed)-16:]
	block := chachaBlock(key, 0, nonce)
	if subtle.ConstantTimeCompare(poly1305(block[:32], macData(aad, ct)), tag) != 1 {
		return nil, errors.New("tag mismatch")
	}
	return chachaXOR(key, nonce, 1, ct), nil
}
