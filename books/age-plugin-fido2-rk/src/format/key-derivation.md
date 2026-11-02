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
as exactly two lowercase hexadecimal digits (`03` for flags `0x03`). Which
derivation applies is the credential's kind (see
[Credentials](credentials.md#flags)); a symmetric credential's is in [Symmetric
credentials](symmetric.md#derivation).

{{#option O-174abe}}

{{#option O-fbd5f6}}

<!-- provenance pending -->

**RK-format-d6da99** — For an `mlkem1024p384` credential (kind `00`):

```
seed = HKDF-SHA256(IKM = H, salt = empty,
                   info = "age-plugin-fido2-rk/v1/mlkem1024p384/flags=" ‖ F,
                   L = 32)
```

The key pair is the HPKE `DeriveKeyPair(seed)` of KEM `0x0051`, ML-KEM-1024
with P-384, as Go's `crypto/hpke` implements it
(`hpke.MLKEM1024P384().DeriveKeyPair`). Its public key is 1,665 bytes.

**RK-format-43cf40** — For an `mlkem768x25519` credential (kind `01`):

```
seed = HKDF-SHA256(IKM = H, salt = empty,
                   info = "age-plugin-fido2-rk/v1/mlkem768x25519/flags=" ‖ F,
                   L = 32)
```

The 32-byte `seed` is the age hybrid identity's seed: the identity is the one
age's `ParseHybridIdentity` returns for the bech32 string with HRP
`AGE-SECRET-KEY-PQ-` encoding `seed`.

**RK-format-e07692** — For an X25519 credential (kind `10`):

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
ASCII, for example `age-plugin-fido2-rk/v1/mlkem1024p384/flags=03`.

Any other spelling of the flags (`3`, a raw byte, or upper case once a flags
byte can hold a letter) derives a different key, so the test vectors pin this
exactly. Printable `info` strings let a reimplementation copy them as literals.

The plugin implements no KEM itself. For `mlkem768x25519` and X25519 all KEM
arithmetic is age's: the plugin derives a seed and hands it to age. Going
through the bech32 string is a workaround: age 1.3 has no constructor that
takes a seed directly, and the encoding is fixed by the age specification.
[Memory](../host/memory.md) covers the cost of that string. For `mlkem1024p384`
it is the Go standard library's `crypto/hpke`, which takes the seed as bytes.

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
