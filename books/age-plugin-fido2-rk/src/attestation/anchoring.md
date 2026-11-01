<!-- SPDX-License-Identifier: CC0-1.0
  -- SPDX-FileContributor: Jaxxen & age-plugin-fido2-rk contributors
  -->

# Anchoring rederived recipients

Attestation happens once, at `generate`. A recipient rederived later by
`recipients` is not attested again — CTAP cannot do that — so it needs another
way to be trusted.

## Equality is enough

A recipient is derived from its credential's unique `hmac-secret` output. If a
recipient rederived now *equals* one that was attested at `generate`, it comes
from the attested credential. Nothing more is needed, and the user already keeps
the attested recipient wherever they use it — typically in `.sops.yaml`.

{{#quote Q-b4a677}}

<!-- provenance pending -->

**RK-attest-ade6b4** — The anchor for a rederived recipient is a recipient the
user already has. The plugin stores nothing, on the host or on the
authenticator, to remember what it attested.

Storing creation-time evidence on the authenticator (in the large-blob store or
in credential metadata), issuing receipts, or embedding evidence in the
recipient were all considered and rejected as more complex than the plugin
warrants: each needs storage management, and equality already settles the
question.

## `--expect`

{{#quote Q-c279a0}}

<!-- provenance pending -->

**RK-attest-9a0647** — `recipients --expect` takes recipient strings and file
paths. It reads each file read-only and collects every `age1fido2-rk1…` string
in it. It then marks each rederived recipient with one of:

| Mark | Meaning |
|---|---|
| `✓ matches attested recipient (from <source>)` | an expected recipient is identical, and its flags say attested |
| `matches, but generated with --no-attestation` | identical, but attestation was skipped at generate |
| `tampered: same credential, altered flags` | an expected recipient has this credential's public key but a different flags byte |
| `no match in <source>` | nothing expected corresponds to this credential |

**RK-attest-f84bf8** — With `--expect` and no argument, the plugin looks for
`.sops.yaml` the way sops does: in the current directory, then each parent in
turn, stopping at `/`. It names the file it used. If none is found, it fails
with a hint to pass a file or recipient.

**RK-attest-51c97b** — Without `--expect`, every rederived recipient is labeled
`not attestation-checked: compare with a recipient you published, or use
--expect`.

The plugin never implies attestation it did not check.

## Tampered

<!-- provenance pending -->

**RK-attest-75d40b** — An expected recipient is reported as tampered when its
public key equals this credential's, but its flags byte differs from the
credential's `user.id` flags.

Because the flags are bound into the [key
derivation](../format/key-derivation.md), nobody can produce a valid recipient
with different flags for the same credential. A recipient whose flags were
edited and re-checksummed is therefore detectable: its public key belongs to
this credential, but no derivation under its flags produces it.

A [symmetric](../format/symmetric.md) recipient is matched the same way, by its
credential ID and credential public key, and encrypting to one whose flags were
altered is refused outright (see [Encrypting to a symmetric
credential](../authenticator/encrypt.md)).

## What anchoring cannot do

<!-- provenance pending -->

**RK-attest-592a64** — Anchoring protects against a rogue *device*, not against
an edited `.sops.yaml`. Whoever can edit that file can replace the recipient
outright, attested flag and all.

That threat belongs to the repository: a protected `main`, reviewed merge
requests, signed commits. The README says so.

## Not during encryption or decryption

<!-- provenance pending -->

**RK-attest-fb3500** — The plugin checks attestation only at `generate` and in
`recipients`. It reads no expected recipients, environment variables or files
during age or sops operations.

At encryption time the plugin sees recipient strings but has no key to verify
them against, so a check there would read a claim, not a proof. At decryption
time it is moot: a rogue device does not hold the secret and can decrypt
nothing.
