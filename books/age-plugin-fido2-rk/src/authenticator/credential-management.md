<!-- SPDX-License-Identifier: CC0-1.0
  -- SPDX-FileContributor: Jaxxen & age-plugin-fido2-rk contributors
  -->

# Credential management

The commands that read or remove credentials. Their user-facing form is in
[Commands](../interface/commands.md); this chapter specifies what they do on the
authenticator.

## Listing

{{#quote Q-96216a}}

{{#option O-3ddcbb}}

<!-- provenance pending -->

**RK-ctap-57f2c0** — `list` uses credential management (`cm` permission) to
enumerate this RP's credentials. For each, it shows the label (or `-` when there
is none), the creation date and age from `user.id`, the flags decoded (UV, KEM,
platform set, attested), and a credential-ID prefix, followed by the free slot
count when `authenticatorGetInfo` reports one. It needs no touch.

The creation date makes `list` a rotation audit read from the key alone: which
credentials exist, where they may be used, and how old each one is.

**RK-ctap-ab9e8a** — `list` reports credentials of this RP that fail `user.id`
validation as foreign, by credential-ID prefix, without decoding them.

## Rederiving recipients

{{#quote Q-dd18fa}}

<!-- provenance pending -->

**RK-ctap-327586** — `recipients` makes the same assertions as decrypting (one
per UV group needed by the credentials present) and prints, for every valid
credential, its label, fingerprint and recipient. With `--native` it prints the
native recipient instead, and skips `--no-uv`, symmetric and `mlkem1024p384`
credentials with a note.

**RK-ctap-0ce279** — When the key holds [symmetric
credentials](../format/symmetric.md), `recipients` also reads their public keys
with credential management, so its token carries `cm` as well as `ga`.

**RK-ctap-7662cf** — `recipients` shows a credential's label only when the
assertion was user-verified, because CTAP withholds `user.name` otherwise; a
`--no-uv` credential listed through a UP-only assertion is shown by
credential-ID prefix.

Attestation status and the `--expect` comparison are specified in
[Anchoring](../attestation/anchoring.md).

## Pinned identities

{{#quote Q-26939a}}

<!-- provenance pending -->

**RK-ctap-3e75e0** — `pinned-identities` makes the same assertions as
`recipients` and prints, for every valid credential, its label and its pinned
identity: kind `0x02`, or kind `0x03` for a UV credential that is not symmetric.

The name is deliberately distinct from `identity`, which prints a universal
constant rather than per-credential strings.

## Deleting

<!-- provenance pending -->

**RK-ctap-ad2cfc** — `delete` takes an exact label or a credential-ID prefix
that matches exactly one credential. An ambiguous prefix is an error listing the
matches. A credential without a label can only be named by prefix.

**RK-ctap-c5048b** — `delete` asks for confirmation, warning that files
encrypted only to that credential become unrecoverable, and then deletes it with
credential management.

**RK-ctap-59933e** — Apart from `delete`, the plugin removes a credential only
immediately after `generate` created it: when its attestation failed to verify
(see [Policy](../attestation/policy.md)), or when `generate` detected a relay
(see [Generating a credential](generate.md#detecting-a-relay)). Nothing else the
plugin does changes or removes anything on the authenticator.
