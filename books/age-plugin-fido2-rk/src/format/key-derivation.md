<!-- SPDX-License-Identifier: CC0-1.0
  -- SPDX-FileContributor: Jaxxen & age-plugin-fido2-rk contributors
  -->

# Key derivation

From a credential's `hmac-secret` output to an age key pair. Everything here
runs under [Memory](../host/memory.md): the inputs and outputs are secret.

## The salt

<!-- provenance pending -->

**RK-format-93d5b5** — Every `hmac-secret` request uses exactly one salt:
`SHA-256("age-plugin-fido2-rk/v1/salt")`, the ASCII string hashed with no
terminator.

The salt is public and constant. The secret is the authenticator's
per-credential `CredRandom`, which never leaves the device. A constant salt is
what makes the output a stable long-term secret, and so what makes a public
recipient possible; the [threat model](../foundations/threat-model.md) states
the consequence.

**RK-format-525291** — The secret depends on whether the request carried user
verification: CTAP keeps separate `CredRandomWithUV` and `CredRandomWithoutUV`
values. A UV credential's secret is always the with-UV output; a `--no-uv`
credential's secret is always the without-UV output.

Mixing the two up silently produces a valid-looking recipient that nothing can
ever decrypt. [Generating a credential](../authenticator/generate.md) shows
where that trap lies.

## The hmac output

<!-- provenance pending -->

**RK-format-00cc5f** — The plugin rejects any `hmac-secret` output that is not
exactly 32 bytes, and treats the credential as unusable for that request.

## Derivation

Let `H` be the 32-byte hmac output and `F` the credential's flags byte written
as exactly two lowercase hexadecimal digits (`0b` for flags `0x0b`).

{{#option O-174abe}}

<!-- provenance pending -->

**RK-format-b3019b** — For a post-quantum credential (flag bit 3 clear):

```
seed = HKDF-SHA256(IKM = H, salt = empty,
                   info = "age-plugin-fido2-rk/v1/mlkem768x25519/flags=" ‖ F,
                   L = 32)
```

The 32-byte `seed` is the age hybrid identity's seed: the identity is the one
age's `ParseHybridIdentity` returns for the bech32 string with HRP
`AGE-SECRET-KEY-PQ-` encoding `seed`.

**RK-format-e3816b** — For a classic credential (flag bit 3 set):

```
sk = HKDF-SHA256(IKM = H, salt = empty,
                 info = "age-plugin-fido2-rk/v1/x25519/flags=" ‖ F,
                 L = 32)
```

`sk` is the age X25519 identity's scalar: the identity is the one age's
`ParseX25519Identity` returns for the bech32 string with HRP `AGE-SECRET-KEY-`
encoding `sk`.

**RK-format-13948b** — `F` enters `info` as text: exactly two lowercase,
zero-padded hexadecimal digits. Every `info` string is therefore printable
ASCII, for example `age-plugin-fido2-rk/v1/mlkem768x25519/flags=0b`.

Any other spelling of the flags (`0B`, `b`, a raw byte) derives a different key,
so the test vectors pin this exactly. Printable `info` strings let a
reimplementation copy them as literals.

All ML-KEM and X25519 arithmetic is age's. The plugin derives a seed and hands
it to age; it implements no KEM itself. Going through the bech32 string is a
workaround: age 1.3 has no constructor that takes a seed directly, and the
encoding is fixed by the age specification. [Memory](../host/memory.md) covers
the cost of that string.

## Why the flags are in `info`

<!-- provenance pending -->

**RK-format-455490** — Because `F` is bound into the derivation, a recipient
whose flags byte was altered encodes a public key that the authenticator will
never derive. Flags therefore cannot be edited in a recipient without detection.

This is what lets [Anchoring](../attestation/anchoring.md) report *tampered*
rather than trusting a flags byte anyone could flip and re-checksum.

## Independence

HKDF outputs under different `info` strings are independent. A future break of a
classic key, by a quantum computer for instance, reveals neither the hmac output
nor any other key derived from it. That property is not needed by v1, which
derives one key per credential, but it means a future multi-key derivation would
not weaken existing keys (see [Deferred](../roadmap/deferred.md)).
