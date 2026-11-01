<!-- SPDX-License-Identifier: CC0-1.0
  -- SPDX-FileContributor: Jaxxen & age-plugin-fido2-rk contributors
  -->

# Generating a credential

`generate` creates one resident credential and prints its recipient. It is the
only command that changes what is on the authenticator besides `delete`.

## Before any touch

<!-- provenance pending -->

**RK-ctap-a1bade** — `generate` validates everything it can before asking for
user verification: the label (encoding and length; uniqueness is checked once a
token is held), any `--display-name`, the option combination, and the device's
state.

**RK-ctap-99e349** — Without `--name`, and with a terminal, `generate` asks for
the label before anything else: `label (optional, up to 25 bytes):`. An empty
answer means no label.

**RK-ctap-98c567** — `generate` refuses, before any prompt:

- a UV credential on a device with neither a PIN set nor built-in UV configured,
  with a hint to set a PIN;
- `--no-uv` while the device's `alwaysUv` option is on;
- `--native` together with `--no-uv`;
- `--symmetric` together with `--classic` or `--native`;
- any request when the device reports no remaining resident-credential slots,
  with a hint to `list` and `delete`.

`--no-uv` on a device with no PIN and no built-in UV is allowed: it is exactly
what was asked for.

## The alwaysUv hazard

<!-- provenance pending -->

**RK-ctap-25aae8** — The plugin never creates a `--no-uv` credential on a device
with `alwaysUv` enabled, and when a `--no-uv` stanza cannot be decrypted on a
device that has since enabled `alwaysUv`, it names that as the cause.

With `alwaysUv` on, every assertion carries UV, so the authenticator returns the
with-UV secret. A `--no-uv` credential's secret is the without-UV one. Once
`alwaysUv` is switched on, that credential can never produce its secret again on
that key, and files encrypted only to it are lost. The README warns about this.

## Creating

<!-- provenance pending -->

**RK-ctap-c0ee04** — `generate` obtains one token with `mc` and `cm`
permissions, checks the label's uniqueness with credential management, then
sends `authenticatorMakeCredential` with the parameters in
[Credentials](../format/credentials.md) and the clientDataHash
`SHA-256("age-plugin-fido2-rk/v1/attest" ‖ user.id)`.

Creating a resident credential needs a PIN or built-in UV whenever a PIN is set,
even for a `--no-uv` credential. `makeCredUvNotRqd` relaxes that only for
non-resident credentials.

## Obtaining the secret

<!-- provenance pending -->

**RK-ctap-a6bc3c** — For a UV credential on a device that advertises
`hmac-secret-mc`, `generate` requests the hmac output in the same
`authenticatorMakeCredential` call. One touch creates the credential and yields
its recipient.

Pending spike [`hmac-mc`](../reference/spikes.md#hmac-mc): the dev key
advertises `hmac-secret-mc`; the spike confirms the output arrives in the
makeCredential response, inside the signed authenticator data, and equals a
later with-UV assertion's output.

**RK-ctap-21242e** — For a UV credential on a device without `hmac-secret-mc`,
`generate` follows the creation with an `authenticatorGetAssertion` naming the
new credential, with UV. That costs a second touch.

**RK-ctap-3635fd** — For a `--no-uv` credential, `generate` never uses
`hmac-secret-mc`. It follows the creation with an `authenticatorGetAssertion`
naming the new credential, with user presence only and no pinUvAuthParam, and
derives the recipient from that output.

This is the trap [Key derivation](../format/key-derivation.md) warns about.
Creating the credential needed a UV token, so a `hmac-secret-mc` output would be
the *with-UV* secret, while every later decryption of a `--no-uv` credential
uses the *without-UV* secret. The printed recipient would decrypt nothing, ever.
`--no-uv` generation therefore always takes two touches.

Pending spike [`no-uv-generate`](../reference/spikes.md#no-uv-generate):
confirms that the UP-only assertion during generate yields the same output as a
UP-only assertion during a later decryption.

**RK-ctap-bdbc80** — For a [symmetric credential](../format/symmetric.md),
`generate` requests no `hmac-secret` output at all: there is no long-term key to
derive. Its recipient is built from the credential ID and the credential public
key in the makeCredential response's authenticator data. Generating a symmetric
credential always takes one touch, `--no-uv` included.

## Attestation

{{#option O-a90596}}

<!-- provenance pending -->

**RK-ctap-82d2cb** — Unless `--no-attestation` is given, `generate` verifies the
attestation before printing anything. If verification fails, it deletes the new
credential with credential management and refuses.
[Attestation](../attestation/index.md) specifies the check, the binding and the
policy.

## Output

<!-- provenance pending -->

**RK-ctap-0b7f6a** — On success `generate` prints: the device used; the display
name, with the note that it can be changed but that keeping its technical
details is recommended; the attestation result; the new slot count; the
recipient and its fingerprint; how to decrypt; the sops key line; and a reminder
that the key is the only copy of this credential, with how to add a backup.
`--windows` adds the platform warning and the credential's pinned identity.
`--identity` adds the pinned identity for any credential.

**RK-ctap-a304f1** — If anything fails after the credential exists and
attestation passed (or was skipped), `generate` says "credential created; run
`recipients` to get its recipient". Recipients are rederivable, so nothing is
lost.

The transcript is in [Transcripts](../interface/transcripts.md).
