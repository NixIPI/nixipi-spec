<!-- SPDX-License-Identifier: CC0-1.0
  -- SPDX-FileContributor: Jaxxen & age-plugin-fido2-rk contributors
  -->

# Generating a credential

`generate` creates one resident credential and prints its recipient. It is the
only command that changes what is on the authenticator besides `delete`.

## Before any touch

{{#option O-916b17}}

<!-- provenance pending -->

**RK-ctap-a1bade** — `generate` validates everything it can before asking for
user verification: the label (encoding and length; uniqueness is checked once a
token is held), any `--display-name`, the option combination, and the device's
state.

**RK-ctap-99e349** — Without `--name`, and with a terminal, `generate` asks for
the label before anything else: `label (optional, up to 25 bytes):`. An empty
answer means no label.

**RK-ctap-e7ed09** — `generate` refuses, before any prompt:

- any credential on a device with neither a PIN set nor built-in UV configured,
  `--no-uv` included, with a hint to set a PIN;
- `--no-uv` while the device's `alwaysUv` option is on;
- `--native` unless the credential is a UV credential of kind `mlkem768x25519`
  or X25519 (`--kem mlkem768x25519` or `--kem x25519`);
- `--symmetric` together with `--kem` or `--native`;
- `--kem` naming anything but `mlkem1024p384`, `mlkem768x25519` or `x25519`, as
  a usage error;
- any request when the device's `authenticatorGetInfo` reports no remaining
  resident-credential slots, with a hint to `list` and `delete`.

A key with neither a PIN nor built-in UV offers no credential management, so
nothing on it could be listed, deleted or checked for a duplicate label, and a
symmetric credential's recipient could not be rederived from it. On a key that
can verify by fingerprint but has none enrolled, such as a new YubiKey Bio, the
hint also names enrolling one, as [User verification](user-verification.md)
does.

## The alwaysUv hazard

<!-- provenance pending -->

**RK-ctap-25aae8** — The plugin never creates a `--no-uv` credential on a device
with `alwaysUv` enabled, and when a `--no-uv` stanza cannot be decrypted on a
device that has since enabled `alwaysUv`, it names that as the cause.

With `alwaysUv` on, every assertion carries UV, so the authenticator returns the
with-UV secret. A `--no-uv` credential's secret is the without-UV one. Once
`alwaysUv` is switched on, that credential can never produce its secret again on
that key, and files encrypted only to it are lost. The README warns about this.

Some keys ship with it on: spike [`fresh-key`](../reference/spikes.md#fresh-key)
found a new YubiKey Bio (firmware 5.8.0) reporting `alwaysUv` on, so `--no-uv`
is refused there until it is turned off.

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

Spike [`hmac-mc`](../reference/spikes.md#hmac-mc) found the dev key returning
the output inside the signed authenticator data of its makeCredential response,
equal to a later with-UV assertion's output.

**RK-ctap-21242e** — For a UV credential on a device without `hmac-secret-mc`,
`generate` follows the creation with an `authenticatorGetAssertion` naming the
new credential, with UV. That costs a second touch.

Its token is a fresh one, since the creation consumed the first (see [User
verification](user-verification.md#tokens)), so on a PIN key it also costs a
second PIN entry.

**RK-ctap-3635fd** — For a `--no-uv` credential, `generate` never uses
`hmac-secret-mc`. It follows the creation with an `authenticatorGetAssertion`
naming the new credential, with user presence only and no pinUvAuthParam, and
derives the recipient from that output.

This is the trap [Key derivation](../format/key-derivation.md) warns about.
Creating the credential needed a UV token, so a `hmac-secret-mc` output would be
the *with-UV* secret, while every later decryption of a `--no-uv` credential
uses the *without-UV* secret. The printed recipient would decrypt nothing, ever.
`--no-uv` generation therefore always takes two touches.

Spike [`no-uv-generate`](../reference/spikes.md#no-uv-generate) found the
touch-only output the same on every assertion, so the recipient printed here is
the one later decryptions derive.

**RK-ctap-bdbc80** — For a [symmetric credential](../format/symmetric.md),
`generate` requests no `hmac-secret` output at all: there is no long-term key to
derive. Its recipient is built from the credential ID and the credential public
key in the makeCredential response's authenticator data. Generating a symmetric
credential always takes one touch, `--no-uv` included.

## Detecting a relay

{{#option O-9689f2}}

<!-- provenance pending -->

**RK-ctap-ffda77** — Every `hmac-secret` request `generate` makes, in the
`authenticatorMakeCredential` call or in the follow-up assertion, carries the
fixed salt as both of its salts. Unless the two 32-byte outputs are equal,
`generate` deletes the new credential with credential management and refuses,
reporting a possible relay between the host and the key.

A device relaying a genuine key can re-key the PIN/UV channel and so make the
host derive a recipient from an output only it knows, while attestation and the
assertion signature still verify (see the [threat
model](../foundations/threat-model.md#out-of-scope)). The genuine key returns
two equal outputs for the same salt, as spike
[`hmac-mc`](../reference/spikes.md#hmac-mc) found the dev key doing at
makeCredential and at getAssertion; the host's decryption of them under a
re-keyed secret does not, because the encrypted bytes it decrypts are signed and
cannot be altered to match.

## Attestation

{{#option O-a90596}}

<!-- provenance pending -->

**RK-ctap-82d2cb** — Unless `--no-attestation` is given, `generate` verifies the
attestation before printing anything. If verification fails, it deletes the new
credential with credential management and refuses.
[Attestation](../attestation/index.md) specifies the check, the binding and the
policy.

## Output

{{#option O-3ddcbb}}

<!-- provenance pending -->

**RK-ctap-fb2fd5** — On success `generate` prints: the device used; the display
name, with the note that it can be changed but that keeping its technical
details is recommended; the attestation result; the free slot count; the
recipient and its fingerprint; how to decrypt; the sops key line; and a reminder
that the key is the only copy of this credential, with how to add a backup.
`--identity` adds the pinned identity for any credential.

**RK-ctap-05fc96** — The slot count `generate` prints is read again from
`authenticatorGetInfo` after the credential is created, and is left out when the
key does not report one. When such a key is full, `authenticatorMakeCredential`
fails with `CTAP2_ERR_KEY_STORE_FULL`, and `generate` reports it as the
no-free-slots error, with the same hint.

**RK-ctap-a304f1** — If anything fails after the credential exists and
attestation passed (or was skipped), `generate` says "credential created; run
`recipients` to get its recipient". Recipients are rederivable, so nothing is
lost.

The transcript is in [Transcripts](../interface/transcripts.md).
