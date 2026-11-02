<!-- SPDX-License-Identifier: CC0-1.0
  -- SPDX-FileContributor: Jaxxen & age-plugin-fido2-rk contributors
  -->

# Credentials

A credential is a resident FIDO2 credential created by the plugin. Everything
the plugin needs to know about it later is stored with it on the authenticator,
so nothing about it has to be stored on the host.

## Relying party

<!-- provenance pending -->

**RK-format-ec1ec2** — Every credential is created under the RP ID
`age-plugin-fido2-rk`, with RP name `age-plugin-fido2-rk`.

**RK-format-e56b21** — The RP ID is not, and must never become, a registrable
domain name.

Browsers bind an RP ID to the origin requesting it, so a string that is not a
domain can never be requested by a web page. That keeps every website out of
these credentials by construction. It is also why mobile platform APIs, which
require a verified domain, cannot reach them.

## Creation parameters

{{#quote Q-efe825}}

<!-- provenance pending -->

**RK-format-3b367d** — A credential is created with `rk = true`, the
`hmac-secret` extension enabled, and `pubKeyCredParams` listing ES256 (−7),
EdDSA (−8) and ES384 (−35), in that order.

The plugin never uses the credential's signature for anything but attestation
binding (see [Verification](../attestation/verification.md)), so the algorithm
only has to be one the authenticator accepts. The dev YubiKey (firmware 5.8.0)
offers ES256, EdDSA and ES384, and no RS256.

**RK-format-a42dcb** — A UV credential is created with `credProtect = 3`
(userVerificationRequired). A `--no-uv` credential is created with `credProtect
= 1` (userVerificationOptional).

Level 3 makes a UV credential invisible to anyone without the PIN or the
fingerprint, not just unusable. Level 1 is required for `--no-uv`: CTAP 2.1
hides credentials at level 2 or higher from an empty-allow-list assertion made
without UV, and the plugin must find `--no-uv` credentials without UV.

## user.id

The user handle is the only per-credential storage that is immutable after
creation and returned with every assertion, so it carries everything the plugin
must be able to trust about a credential later.

{{#quote Q-96216a}}

{{#option O-e73e76}}

<!-- provenance pending -->

**RK-format-5517b1** — A credential's `user.id` is, byte for byte:

| Offset | Length | Content |
|---|---|---|
| 0 | 1 | Format version, `0x01` |
| 1 | 1 | Flags (below) |
| 2 | 14 | Random bytes from a CSPRNG, fresh per credential |
| 16 | 2 | Creation date: days since 1970-01-01 UTC, big-endian unsigned |
| 18 | 5–19 | Platform set, ASCII (below) |

The total is at most 37 bytes, within CTAP's 64-byte limit for `user.id`.

The random bytes make every `user.id` unique, which also makes the attestation
challenge unique (see [Policy](../attestation/policy.md)).

**RK-format-cf62af** — `generate` sets the creation date from the host clock. It
is informational: `list` shows it so that credentials can be audited for
rotation from the key alone, and no decision the plugin makes reads it.

CTAP stores no creation time of its own. Two bytes of days cover dates until
2149, and the date is as immutable as the rest of `user.id`.

## Flags

{{#option O-b16356}}

{{#quote Q-4bd70a}}

{{#quote Q-e1df64}}

{{#option O-17e099}}

<!-- provenance pending -->

**RK-format-761baf** — The flags byte is defined bit by bit:

| Bit | Mask | Meaning |
|---|---|---|
| 0 | `0x01` | UV required: the secret is derived with user verification |
| 1 | `0x02` | Created with attestation, and the attestation verified |
| 2 | `0x04` | Platform set includes `Windows` (reserved; never set in v1) |
| 3 | `0x08` | Platform set includes `macOS` (reserved; never set in v1) |
| 4–5 | `0x30` | Kind (below) |
| 6–7 | `0xC0` | Reserved; zero |

**RK-format-e45ae2** — The kind field, bits 4 and 5, says how the credential's
secret protects a file key:

| Bits 5–4 | Value | Kind | Display token |
|---|---|---|---|
| `00` | `0x00` | `mlkem1024p384`, post-quantum hybrid, through `crypto/hpke` (the default) | `PQ1024` |
| `01` | `0x10` | `mlkem768x25519`, post-quantum hybrid, age's own | `PQ768` |
| `10` | `0x20` | X25519, classic | `X25519` |
| `11` | `0x30` | Symmetric: a fresh secret per file (see [Symmetric credentials](symmetric.md)) | `Sym` |

The default is all zeros. A credential is one kind, so a KEM and the symmetric
mode cannot both be claimed: no value of the field means both.

**RK-format-2bb6ae** — The KEM, and whether the credential is symmetric, are
properties of the credential: one credential produces exactly one recipient, of
exactly one kind.

One `hmac-secret` output could derive any number of independent keys, but
everything that matters about a key — its user verification, its platforms, its
attestation — belongs to the credential, and a leak of the output leaks every
key derived from it. One credential, one recipient keeps the unit of policy and
the unit of compromise the same.

**RK-format-c03eb7** — The plugin treats a credential as foreign, and skips it
with a debug note, when its version byte is not `0x01`, when bit 6 or 7 is set,
when bit 2 or 3 is set (in v1), or when its platform set does not equal the rendering
of its flag bits exactly.

Bit 1 is set at creation whenever attestation is requested. If verification then
fails, the credential is deleted before anything else happens (see
[Policy](../attestation/policy.md)), so a surviving credential with bit 1 set is
one whose attestation verified.

## Platform set

{{#quote Q-3e01a6}}

<!-- provenance pending -->

**RK-format-7d0904** — The platform set is rendered from the flag bits: the
members present, in the fixed order `macOS`, `Windows`, `Linux`, joined by `+`.
`Linux` is always present.

| Bit 3 | Bit 2 | Platform set |
|---|---|---|
| 0 | 0 | `Linux` |
| 0 | 1 | `Windows+Linux` (not issued in v1) |
| 1 | 0 | `macOS+Linux` (not issued in v1) |
| 1 | 1 | `macOS+Windows+Linux` (not issued in v1) |

The order is fixed rather than sorted because ASCII sorting puts `Windows`
before `macOS`. What the set *means* is specified in [Platform
sets](../platforms/platform-sets.md).

## user.name

The label is the user's own name for a credential, such as `laptop` or `backup`.
It is optional.

{{#option O-538b19}}

{{#option O-197aeb}}

<!-- provenance pending -->

**RK-format-b8b932** — A credential's `user.name` is its label when it has one,
and is omitted when it does not. A label is valid UTF-8, has no control
characters, is at most 25 bytes, and is unique among this RP's labeled
credentials on the authenticator.

**RK-format-1e98fe** — The plugin reads an empty `user.name` as no label.

A label is never empty, and spike [`canokey`](../reference/spikes.md#canokey)
found an authenticator returning an empty `user.name` for a credential created
without one.

**RK-format-23139e** — There is no default label. With `--name`, `generate` uses
that label. Without it, `generate` asks for one when it has a terminal (`label
(optional, up to 25 bytes):`), and an empty answer means no label. Without
`--name` and without a terminal, the credential has no label.

A hostname default was considered and rejected: a security key carries its
credentials to every machine it is plugged into, so the name of the machine it
was created on says little. The creation date lives in `user.id`.

**RK-format-d22f1d** — A credential without a label is referred to by a prefix
of its credential ID wherever a label would otherwise identify it.

## user.displayName

{{#quote Q-8cc59a}}

{{#quote Q-7cf8b1}}

{{#quote Q-d04ee7}}

{{#quote Q-da40c5}}

{{#quote Q-6c272e}}

{{#option O-0e2bfb}}

{{#quote Q-5eb1af}}

{{#option O-24fceb}}

<!-- provenance pending -->

**RK-format-ae4328** — A credential's `user.displayName` is, by default,
`<label> - Age - <platform> - <kind>`, followed by ` - no-UV` for a `--no-uv`
credential. Without a label it is `Age - <platform> - <kind>[ - no-UV]`, with no
leading separator. `<kind>` is the kind's display token (`PQ1024`, `PQ768`,
`X25519` or `Sym`, see [Flags](#flags)); `<platform>` abbreviates the platform
set:

| Platform set (`user.id`) | `<platform>` |
|---|---|
| `Linux` | `Linux` |
| `Windows+Linux` | `Win+Linux` (not issued in v1) |
| `macOS+Linux` | `mac+Linux` (not issued in v1) |
| `macOS+Windows+Linux` | `mac+Win+Linux` (not issued in v1) |

| Credential | Display name |
|---|---|
| default | `laptop - Age - Linux - PQ1024` |
| default, no label | `Age - Linux - PQ1024` |
| `--kem mlkem768x25519` | `ci - Age - Linux - PQ768` |
| `--kem x25519 --no-uv` | `ci-touch - Age - Linux - X25519 - no-UV` |

The label comes first so it survives truncation in narrow interfaces and so
lists sort by it. The display name is what ykman and Yubico Authenticator
show. `user.id` keeps the full platform names;
only the display name abbreviates them.

**RK-format-cbe6a4** — The display name is at most 64 bytes, so no authenticator
truncates it. The label budget is 25 bytes for every credential: 64 bytes minus
the longest suffix any platform set can produce, ` - Age - mac+Win+Linux -
X25519 - no-UV` (39 bytes), as if macOS had been supported from the start.

A single budget means a label that fits one credential fits any other, now and
after macOS arrives. `PQ1024` is exactly as long as `X25519`, so the default
kind did not change it.

**RK-format-5daecc** — `generate --display-name TEXT` replaces the whole display
name with `TEXT` (valid UTF-8, no control characters, at most 64 bytes). In that
case, and whenever it composes the default, `generate` notes that the display
name can be changed later — with `--display-name` at creation or with tools such
as ykman afterwards — and recommends keeping the technical details, because
credential lists such as ykman's show them.

**RK-format-bda105** — The display name is informational. Other tools can rename
it, so no decision the plugin makes reads it; enforcement uses `user.id` alone.
