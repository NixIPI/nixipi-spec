<!-- SPDX-License-Identifier: CC0-1.0
  -- SPDX-FileContributor: Jaxxen & age-plugin-fido2-rk contributors
  -->

# Recipients

A recipient is what an encryptor needs: a public key, plus the flags that say
how the matching secret is unlocked. It is public by design and can be
published, committed and shared.

## Encoding

{{#quote Q-6f67cc}}

{{#option O-fbd5f6}}

<!-- provenance pending -->

**RK-format-730bbe** — A recipient is the age plugin recipient string with HRP
`age1fido2-rk`, whose bech32 data is, byte for byte:

| Offset | Length | Content |
|---|---|---|
| 0 | 1 | Format version, `0x01` |
| 1 | 1 | Flags: the credential's `user.id` flags byte, exactly |
| 2 | rest | Public key, by kind (below) |

| Kind | Public key |
|---|---|
| `mlkem1024p384` | the 1,665-byte HPKE public key (`SerializePublicKey`) |
| `mlkem768x25519` | the bech32 data of its native `age1pq1…` recipient |
| X25519 | the 32-byte X25519 public key, the data of its native `age1…` recipient |

An `mlkem1024p384` recipient is about 2,700 characters long, an
`mlkem768x25519` one about 2,000, like `age1pq1…` itself. A [symmetric
credential](symmetric.md) has a recipient layout of its own.

**RK-format-8b09d3** — There is no separate KEM byte. The KEM is the flags
byte's kind field, so no redundant field can disagree with it.

**RK-format-0693e3** — Flags are public, not encrypted. A recipient is a public
key, and bech32 is an encoding.

Anyone holding a recipient can read whether it needs UV, which platforms its
credential may be used on, whether its creation was attested, and its KEM.
[Anchoring](../attestation/anchoring.md) relies on the flags being readable, and
[key derivation](key-derivation.md) makes them tamper-evident.

## Fingerprint

Comparing two 2,000-character strings by eye is hopeless, so every place the
plugin prints a recipient also prints a short fingerprint.

{{#quote Q-47c618}}

{{#option O-2a95b6}}

<!-- provenance pending -->

**RK-format-72d342** — A recipient's fingerprint is `fp:` followed by the first
16 bytes of `SHA-256` of the recipient string as printed (lower case ASCII),
written as 32 lowercase hexadecimal digits in eight space-separated groups of
four:

```
fp: 9f3a 1c4e 77b0 2d8a e51c 06fb 3a92 c4d1
```

Grouped hexadecimal follows the convention of GPG and SSH fingerprint displays,
and leaves the digits usable by other tooling. It is printed on its own line,
under the line that names the credential.

**RK-format-2248d5** — Fingerprints are informational. No decision the plugin
makes compares fingerprints; comparisons are of full recipient strings.

## Labels

<!-- provenance pending -->

**RK-format-9aaf1a** — A post-quantum recipient carries the age recipient label
`postquantum`. A classic recipient carries no label.

age refuses to encrypt one file to recipients whose labels differ, so a
post-quantum recipient cannot be silently mixed with a classic one: a file
encrypted to both would be only as strong as the classic one. The refusal is
enforced by the encrypting client. Which age and rage versions enforce it for
plugin recipients is recorded in [age and rage](../integrations/age-rage.md).

## Native recipients

{{#option O-4ffcb2}}

{{#option O-fbd5f6}}

<!-- provenance pending -->

**RK-format-63e856** — A credential's native recipient is its public key in
plain age form: `age1pq1…` for `mlkem768x25519`, `age1…` for X25519. It is
printed only on request (`--native`), and only for UV credentials of those two
kinds.

age has no recipient type for `mlkem1024p384`, so an `mlkem1024p384` credential
has no native recipient: encrypting to it always needs the plugin.

A native recipient lets someone encrypt without the plugin installed. That
matters for encryptors on other operating systems, for sops or agenix
repositories edited from several machines, and for age implementations without
plugin support. Encrypting to a post-quantum native recipient needs an age
client with native ML-KEM support (age 1.3 or later).

A native stanza cannot carry the UV bit (see [Stanzas](stanzas.md)), so a
decryptor must assume UV; that is why native recipients exist only for UV
credentials. Decrypting a native stanza needs an identity that opts in to native
stanzas (see [Identities](identities.md)).
