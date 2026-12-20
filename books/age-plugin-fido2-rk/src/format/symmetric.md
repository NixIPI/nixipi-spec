<!-- SPDX-License-Identifier: CC0-1.0
  -- SPDX-FileContributor: Jaxxen & age-plugin-fido2-rk contributors
  -->

# Symmetric credentials

An opt-in alternative to the default public-key mode, for files whose exposure
must stay per-file.

In the default mode, a credential's `hmac-secret` output under the fixed salt
*is* its long-term private key, and every decryption puts it in host memory (see
the [threat model](../foundations/threat-model.md)). A symmetric credential uses
a fresh random salt for every file instead. Each file's wrapping key is then
derived from an `hmac-secret` output that exists for that file only, and a
compromised host exposes only the files actually decrypted or encrypted on it.

The price is that there is no public key: **encrypting needs the security key**,
a touch and, for a UV credential, user verification. Nobody else can encrypt to
a symmetric credential, and every encryption prompts: `sops encrypt` and every
`sops updatekeys` included. Saving an existing file in `sops edit` does not,
because sops keeps the file's data key and wraps nothing again.

## The credential

{{#option O-ea5867}}

{{#option O-17e099}}

{{#option O-24fceb}}

<!-- provenance pending -->

**RK-format-24ebff** — `generate --symmetric` creates a symmetric credential:
its kind is `11`, and it is otherwise created exactly as any other (see
[Credentials](credentials.md)).

**RK-format-aab2e1** — A symmetric credential has no KEM. `--symmetric` cannot
be combined with `--kem` or `--native`.

**RK-format-8756e8** — A symmetric credential's display name uses `Sym` in place
of the KEM, for example `vault - Age - Linux - Sym`.

## The recipient

A symmetric recipient carries no public key to encrypt to. It names the
credential the encryptor must ask for, and carries the credential's public key
so that the encryptor can verify the answer (see [Binding at
encryption](#binding-at-encryption)).

<!-- provenance pending -->

**RK-format-0769e2** — A symmetric recipient is the plugin recipient string with
HRP `age1fido2-rk` whose bech32 data is, byte for byte:

| Offset | Length | Content |
|---|---|---|
| 0 | 1 | Format version, `0x01` |
| 1 | 1 | Flags: the credential's `user.id` flags byte, of kind `11` |
| 2 | 1 | Credential algorithm: `0x01` ES256, `0x02` EdDSA, `0x03` ES384 |
| 3 | 1 | Credential ID length `n` |
| 4 | `n` | Credential ID |
| 4 + `n` | rest | Credential public key: compressed SEC1 point (ES256, ES384) or the 32-byte Ed25519 key |

The flags byte's kind field tells a reader which recipient layout follows.

**RK-format-e5aa76** — A symmetric recipient carries the age recipient label
`postquantum`.

Nothing asymmetric protects a symmetric file, so it is as quantum-safe as the
symmetric primitives, age's 16-byte file key among them. The wrapping key is 256
bits, but the file key it seals is age's, so a symmetric file is capped at 128
bits like every age file (see [Goals](../foundations/goals.md)). Labeling it
`postquantum` lets it share a file with post-quantum recipients, and keeps it
from sharing one with classic recipients.

## Derivation

<!-- provenance pending -->

**RK-format-4625a4** — Each encryption draws a fresh 32-byte salt `S` from a
CSPRNG, and asks the authenticator for the credential's `hmac-secret` output `H`
under `S`. The wrapping key is:

```
K = HKDF-SHA256(IKM = H, salt = empty,
                info = "age-plugin-fido2-rk/v1/symmetric/flags=" ‖ F,
                L = 32)
```

with `F` the flags byte as two lowercase hexadecimal digits, as in [Key
derivation](key-derivation.md).

**RK-format-86021a** — The file key is sealed with ChaCha20-Poly1305 under `K`
with an all-zero nonce, giving a 32-byte body (16-byte file key and 16-byte
tag). `K` is used for exactly one file key, so the fixed nonce never repeats
under a key.

This mirrors age's own scrypt stanza, which seals the file key the same way
under a single-use key.

## The stanza

<!-- provenance pending -->

**RK-format-911a70** — Wrapping a file key for a symmetric recipient produces:

```
-> fido2-rk 1 <uv> sym <salt>
<body>
```

where `<uv>` is `uv` or `up` as for every stanza, `sym` marks the symmetric
kind, and `<salt>` is `S` in unpadded base64.

The default stanza's third argument is always base64 of fixed, much longer
length, so `sym` cannot be mistaken for it.

**RK-format-dad107** — A symmetric stanza names no credential. Like every other
stanza, it carries only the UV bit and what is needed to unwrap — here, the salt
— so files stay unlinkable to their credential.

## Binding at encryption

Attestation at `generate` proves the credential is genuine. But a symmetric
recipient's secret is produced again at *every* encryption, and a rogue device
present then could hand back an output its maker knows.

{{#option O-9689f2}}

<!-- provenance pending -->

**RK-format-5bb601** — At every encryption, the plugin asks for `S` as both of
`hmac-secret`'s salts. It verifies the assertion's signature over the
authenticator data and clientDataHash with the credential public key carried in
the recipient, checks that the authenticator data's RP ID hash is
`SHA-256("age-plugin-fido2-rk")` and that its UV flag matches the recipient's
flags, and checks that the two 32-byte outputs are equal. Only then does it use
`H`, the first of them.

The `hmac-secret` output travels inside the signed authenticator data,
encrypted under the PIN/UV protocol's shared secret, so a valid signature from
the attested credential key proves the authenticator data came from the genuine
credential. It cannot prove that the shared secret was negotiated with that
authenticator: a [relay](../foundations/threat-model.md#out-of-scope) that
re-keys the channel decrypts the output and passes the signed data on
unchanged. Asked for the same salt twice, the genuine credential returns two
equal outputs, and the host decrypting them under a re-keyed secret does not:
the check catches such a relay, though it cannot catch one that only listens.

## Rederiving the recipient

<!-- provenance pending -->

**RK-format-8e76c9** — A symmetric recipient is rederivable from the
authenticator: the credential ID comes back with any assertion, and the public
key from credential management. `recipients` prints it (see [Credential
management](../authenticator/credential-management.md)).
