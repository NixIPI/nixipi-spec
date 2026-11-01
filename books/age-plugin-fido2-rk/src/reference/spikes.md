<!-- SPDX-License-Identifier: CC0-1.0
  -- SPDX-FileContributor: Jaxxen & age-plugin-fido2-rk contributors
  -->

# Verification spikes

Facts the book depends on that have not yet been confirmed against the real
hardware or software. Each spike is a short, throwaway experiment run before the
code that depends on it. A chapter that depends on one says so in a paragraph
opening *Pending spike*.

When a spike passes, its *Pending spike* paragraphs are removed. When it fails,
the chapters it names are changed first, and only then is the code written.

The dev key is a YubiKey 5 with firmware 5.8.0 (`FIDO_2_1`, `hmac-secret-mc`,
`credProtect`, `largeBlobs`, PIN protocols 2 and 1, 87 of 100 slots free).

## multi-hmac

**Checks** that an empty-allow-list assertion carrying `hmac-secret` returns an
`hmac-secret` output for every credential, including those fetched with
`authenticatorGetNextAssertion`.

**If it fails**, decrypting with several credentials on one key costs one touch
per credential rather than one in total.
[Decrypting](../authenticator/decrypt.md) changes. This is the spike most able
to reshape the design, so it runs first.

## ctaphid-cancel

**Checks** that sending `CTAPHID_CANCEL` while the dev key waits for a touch
produces `CTAP2_ERR_KEEPALIVE_CANCEL`, and that the next request is served at
once.

**If it fails**, [Cancellation](../authenticator/cancellation.md) needs another
way to release the key.

## hmac-mc

**Checks** that a makeCredential with `hmac-secret-mc` returns the output inside
the signed authenticator data, and that it equals a later with-UV assertion's
output.

**If it fails**, UV generation takes two touches, as it already does on keys
without the extension ([Generating a credential](../authenticator/generate.md)).

## ctap-conformance

**Checks** the plugin's own CTAP client — PIN protocol 2, assertions with
`hmac-secret`, credential management, selection — against the dev key, cross
checked by reading the same credentials with `fido2-token`. libfido2 is used
from a temporary `nix shell nixpkgs#libfido2` during the spike only; it never
enters the devShell, CI or the binary.

**If it fails**, the client is fixed; no chapter changes.

## passless

**Checks** that passless, the software authenticator in nixpkgs, supports
resident keys, `hmac-secret` and `credProtect` (`fido2-token -I` against it
inside the VM).

**If it fails**, upstream contributions, or swpasskey or
tpm-fido2-thinkpad-linux packaged in the flake; failing those, the virtual-key
test is reduced ([Testing](../engineering/testing.md#conformance-the-virtual-key)).

## sops-pin

**Checks** that sops 3.10 or later passes the plugin's PIN prompt to the
terminal, and that sops wraps the data key separately per recipient.

**If it fails**, [sops](../integrations/sops.md) changes: a minimum version, or
a different way to supply the PIN.

## runtime-secret

**Checks** `runtime/secret`'s behavior with `GOEXPERIMENT=runtimesecret` on and
off, and when building for `GOOS=windows`.

**If it fails**, [Memory](../host/memory.md) changes how Go-heap copies are
handled.

## landlock

**Checks** that the Landlock ruleset applies to every thread (with
`LANDLOCK_RESTRICT_SELF_TSYNC` on the dev kernel, or `AllThreadsSyscall`), and
that hidraw I/O works inside it.

**If it fails**, [Process hardening](../host/process-hardening.md) changes.

## memfd-secret

**Checks** that `memfd_secret` works on the dev kernel (7.2) without boot
parameters.

**If it fails**, the `mlock` fallback becomes the normal path
([Memory](../host/memory.md#secret-buffers)).

## mlockall

**Checks** the plugin's locked and resident memory during a decryption, and how
`mlockall(MCL_FUTURE)` behaves under the 8 MiB limit.

**If it passes better than expected**, `mlockall` may become the default
([Memory](../host/memory.md#whole-process-locking)).

## attestation-object

**Checks** the dev key's attestation object: `packed` format, the certificate
chain's shape under Yubico's current root, and the `hmac-secret-mc` output
inside the signed authenticator data. The captured objects become test fixtures.

**If it fails**, [Verification](../attestation/verification.md) changes.

## bio-token

**Checks** that a YubiKey Bio accepts one built-in-UV token with combined
permissions (`mc` and `cm` for generate, `ga` for decrypt), and that the token's
user-presence spares a separate touch.

**If it fails**, a Bio needs a scan per permission or an extra touch, and the
[transcripts](../interface/transcripts.md) change.

## no-uv-generate

**Checks** that the user-presence-only assertion `generate` makes for a
`--no-uv` credential yields the same output as one made during a later
decryption.

**If it fails**, `--no-uv` generation cannot print a working recipient and the
option is withdrawn until it can.

## silent-hmac

**Checks** whether the dev key returns `hmac-secret` output for assertions with
`up = false`, with and without UV.

**Whatever it finds** is written verbatim into the `--no-uv` warning and the
[threat model](../foundations/threat-model.md).

## encrypt-prompts

**Checks** that age, rage and sops pass the plugin's messages, PIN requests and
confirmations through while *encrypting* — including `sops edit` on save and
`sops updatekeys` — since only [symmetric recipients](../format/symmetric.md)
prompt then.

**If it fails** for a client, symmetric recipients are documented as unusable
with it, and the plugin's fail-fast error names the client ([Encrypting to a
symmetric credential](../authenticator/encrypt.md)).

## two-salt

**Checks** that the dev key returns both outputs when an assertion carries two
`hmac-secret` salts, for every credential of an empty-allow-list assertion.

**If it fails**, every salt costs its own assertion and touch, and
[Decrypting](../authenticator/decrypt.md) changes accordingly.
