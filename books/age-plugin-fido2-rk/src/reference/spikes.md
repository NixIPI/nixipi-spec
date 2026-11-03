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

**Result**, on the dev key, 2026-10-23: passed. One discovered assertion with UV
returned both credentials, each with its `hmac-secret` output.

## ctaphid-cancel

**Checks** that sending `CTAPHID_CANCEL` while the dev key waits for a touch
produces `CTAP2_ERR_KEEPALIVE_CANCEL`, and that the next request is served at
once.

**If it fails**, [Cancellation](../authenticator/cancellation.md) needs another
way to release the key.

**Result**, on the dev key, 2026-11-01: passed. While an
`authenticatorSelection` waited for a touch, the key sent up-needed keepalives;
`CTAPHID_CANCEL` brought `CTAP2_ERR_KEEPALIVE_CANCEL` within 4 ms, and the next
request, a getInfo, was answered in 24 ms.

## hmac-mc

**Checks** that a makeCredential with `hmac-secret-mc` returns the output inside
the signed authenticator data, and that it equals a later with-UV assertion's
output.

**If it fails**, UV generation takes two touches, as it already does on keys
without the extension ([Generating a credential](../authenticator/generate.md)).

**Result**, on the dev key, 2026-11-02: passed. The makeCredential response
carried the `hmac-secret-mc` output inside its signed authenticator data, equal
to a later with-UV assertion's output. With the same salt given as both salts,
the two outputs were equal at makeCredential and at getAssertion, as the relay
check at [`generate`](../authenticator/generate.md#detecting-a-relay) needs.

## ctap-conformance

**Checks** the plugin's own CTAP client — PIN protocol 2, assertions with
`hmac-secret`, credential management, selection — against the dev key, cross
checked by reading the same credentials with `fido2-token`. libfido2 is used
from a temporary `nix shell nixpkgs#libfido2` during the spike only; it never
enters the devShell, CI or the binary.

**If it fails**, the client is fixed; no chapter changes.

**Result**, on the dev key, 2026-11-02: passed, after one change to the
design. `generate` created a credential of each kind — the default ML-KEM-1024
with P-384, ML-KEM-768 with X25519 under `--native` and `--identity`, X25519
under `--no-uv`, and symmetric — each attested through Yubico's chain.
`recipients` derived all four recipients again, and
`--expect` matched each. A file encrypted to the ML-KEM-1024, ML-KEM-768 and
symmetric recipients decrypted with age and with rage, and with a pinned
identity; the touch-only file decrypted without a PIN, and the native recipient
with its opt-in identity. `fido2-token` listed the same credentials, `uvreq` on
the UV ones and `uvopt` on the touch-only one, and `delete` removed each. After
a decryption canceled with Ctrl+C before the touch, the next request was served
without a replug.

On 2026-11-03 the final build, which obtains a fresh token for each later
request, repeated the run with three keys plugged in: the dev key, a second
YubiKey 5 and a YubiKey Bio. `devices` marked all three for touch selection,
and the key touched was the one used, in command mode and under age; touched
for a file it held no credential for, the Bio was refused. rage encrypted to
three symmetric credentials in one process, a decryption needed and got a
second user-verified assertion, a wrong PIN was reported with the tries left,
and sops encrypted to and decrypted with a credential on the dev key.

The change: the token that created a credential could not delete it.
`authenticatorCredentialManagement` answered `CTAP2_ERR_PIN_AUTH_INVALID`, and a
fresh token with `cm` deleted it. This is CTAP 2.1's rule, which clears a
token's permissions after a makeCredential or getAssertion with user presence;
QEMU's CanoKey and the mock kept them, so nothing had found it. [User
verification](../authenticator/user-verification.md#tokens) now obtains a fresh
token for each later request, and the [mock](../engineering/conformance.md#the-mock)
follows CTAP 2.1.

## passless

**Checks** that passless, the software authenticator in nixpkgs, supports
resident keys, `hmac-secret` and `credProtect` (`fido2-token -I` against it
inside the VM).

**If it fails**, upstream contributions, or swpasskey or
tpm-fido2-thinkpad-linux packaged in the flake; failing those, the virtual-key
test is reduced ([Testing](../engineering/testing.md#conformance-the-virtual-key)).

**Result**, from source, 2026-11-01: fails as packaged. passless 0.20.2 keeps a
per-credential `hmac-secret` secret, but its `authenticatorGetInfo` advertises
only the `credProtect` extension, so [device
selection](../authenticator/device-selection.md) would reject it. Advertising
`hmac-secret` upstream is the first route.

Superseded by [`canokey`](#canokey): the virtual-key test uses QEMU's emulated
CanoKey instead.

## canokey

**Checks** whether QEMU's emulated CanoKey (`canokey-qemu` in nixpkgs) can stand
in for passless as the virtual key: whether, seen by a NixOS VM through its own
kernel's HID path, it supports what the plugin needs.

**If it fails**, the virtual-key test keeps passless as its plan.

**Result**, in a NixOS VM test on nixos-26.05 (`qemu_test` with
`canokeySupport`, from the binary cache, and canokey-qemu 0-unstable-2026-03-24),
2026-11-02: passed as a stand-in, with limits. The guest saw a USB HID device
advertising `FIDO_2_1`, `hmac-secret`, `credProtect`, `credMgmt` and PIN
protocols 2 and 1, with room for 64 resident credentials, and the device
approves user presence itself. With
a PIN set, it behaved as the hardware spikes found the dev key behaving: equal
outputs for the same salt given twice, and distinct ones for distinct salts; a
touch-only output that stayed the same across assertions and differed from the
with-UV one; a `credProtect` level 3 credential refused to a touch-only
assertion by ID and hidden from a touch-only discovery, which found only the
level 1 credential, without its `user.name`; one empty-allow-list assertion
with UV returning all four resident credentials through `getNextAssertion`,
each with the output a by-ID assertion gave; a 37-byte `user.id`, a 25-byte
UTF-8 label and a 64-byte display name returned intact by assertions and by
credential management; and a deleted credential then answering
`CTAP2_ERR_NO_CREDENTIALS`. From ES256, EdDSA and ES384 it chose ES256; it does
not support ES384.

Its limits as a virtual key: it does not advertise `hmac-secret-mc`, so
`generate` takes the two-touch path there; it refuses `up = false`
(`CTAP2_ERR_UNSUPPORTED_OPTION`) and answers at once, so neither a touch timeout
nor `CTAPHID_CANCEL` during a wait can be exercised against it; and its
attestation is `packed`, with one leaf, `CanoKey Serial 11111111`, issued by
`CanoKeys FIDO Attestation Root CA No.1`, from a key published with the
emulator's source, which the embedded roots reject, as they must.

It also found two things any authenticator may do. A credential created without
`user.name` comes back with an empty one. And CTAP 2.1 scopes tokens:
`getCredsMetadata` and `enumerateRPs` refuse a token that has a permissions RP
ID (`CTAP2_ERR_PIN_AUTH_INVALID`), while `makeCredential` and `getAssertion`
bind an unbound token to their RP. One unbound token with `mc` and `cm` read the
slot count, enumerated this RP's credentials, created one, then enumerated and
deleted again, but could no longer read the slot count; `getInfo` reports no
`remainingDiscoverableCredentials`. Whether the dev key enforces the same is
for [`ctap-conformance`](#ctap-conformance).

## sops-pin

**Checks** that sops 3.10 or later passes the plugin's PIN prompt to the
terminal, and that sops wraps the data key separately per recipient.

**If it fails**, [sops](../integrations/sops.md) changes: a minimum version, or
a different way to supply the PIN.

**Result**, with a stand-in plugin under sops 3.13.3, 2026-11-01: passed. sops
passed the plugin's secret request and confirmation to the terminal, encrypting
and decrypting, and wrapped the data key separately for each recipient. It did
not show the plugin's messages, even with `--verbose`.

## runtime-secret

**Checks** `runtime/secret`'s behavior with `GOEXPERIMENT=runtimesecret` on and
off, and when building for `GOOS=windows`.

**If it fails**, [Memory](../host/memory.md) changes how Go-heap copies are
handled.

**Result**, on the dev machine (linux/amd64, Go 1.26.10), 2026-11-01: passed. A
64 KiB canary allocated inside `secret.Do` was erased by the next garbage
collection in 20 of 20 runs; allocated outside it, it survived in 20 of 20. The
package exists only with the experiment, so the plugin needs a build-tagged
split. For `GOOS=windows` it builds, but `secret.Do` only calls its function:
the package protects linux/amd64 and linux/arm64 alone, and not goroutines
started inside `secret.Do`.

## landlock

**Checks** that the Landlock ruleset applies to every thread (with
`LANDLOCK_RESTRICT_SELF_TSYNC` on the dev kernel, or `AllThreadsSyscall`), and
that hidraw I/O works inside it.

**If it fails**, [Process hardening](../host/process-hardening.md) changes.

**Result**, on the dev kernel (7.2) and the dev key, 2026-11-01: passed.
Landlock ABI 10, and `landlock_restrict_self` with `LANDLOCK_RESTRICT_SELF_TSYNC`
restricted every thread, six of which existed beforehand: each was refused file
creation and TCP connect, and could still write `/dev/null`. A control without
the flag left those threads unrestricted. With the ruleset applied before the
device was opened, the key's hidraw node opened read-write and answered CTAPHID
INIT and getInfo.

## memfd-secret

**Checks** that `memfd_secret` works on the dev kernel (7.2) without boot
parameters.

**If it fails**, the `mlock` fallback becomes the normal path
([Memory](../host/memory.md#secret-buffers)).

**Result**, on the dev kernel (7.2.11), 2026-11-01: passed. `memfd_secret`
worked without boot parameters: created, sized, mapped, written and read.

## mlockall

**Checks** the plugin's locked and resident memory during a decryption, and how
`mlockall(MCL_FUTURE)` behaves under the 8 MiB limit.

**If it passes better than expected**, `mlockall` may become the default
([Memory](../host/memory.md#whole-process-locking)).

**Result so far**, 2026-11-01: worse than expected. A Go program with 2.5 MB
resident already maps 1.2 GB of address space, so under the 8 MiB limit
`mlockall` fails with `ENOMEM` even with `MCL_CURRENT` alone, at start.

**Result**, on the dev key, 2026-11-02: as above. During a decryption the
plugin peaked at 6.9 MB resident, mapping 1.26 GB, with 0 kB locked. With
`AGE_FIDO2_RK_MLOCKALL=1` the figures were the same, because under the 8 MiB
limit the plugin does not attempt `mlockall`. It stays opt-in.

## attestation-object

**Checks** the dev key's attestation object: `packed` format, the certificate
chain's shape under Yubico's current root, and the `hmac-secret-mc` output
inside the signed authenticator data. The captured objects stay out of every
repository, since their authenticator data and leaf certificate carry the key's
AAGUID; the tests use generated chains.

**If it fails**, [Verification](../attestation/verification.md) changes.

**Result**, on the dev key, 2026-10-23 and 2026-11-02: passed, with a change to
the trust anchors. The attestation is `packed`, with UP, UV and AT set and the
`hmac-secret-mc` output inside the signed authenticator data. Its `x5c` holds
the leaf alone, issued by "Yubico FIDO Attestation B2 1", so that intermediate
is embedded beside the roots ([Verification](../attestation/verification.md)).

## bio-token

**Checks** that a YubiKey Bio accepts one built-in-UV token with combined
permissions (`mc` and `cm` for generate, `ga` for decrypt), and that the token's
user-presence spares a separate touch.

**If it fails**, a Bio needs a scan per permission or an extra touch, and the
[transcripts](../interface/transcripts.md) change.

**Result**, on a YubiKey Bio, Multi-protocol Edition (firmware 5.8.0), with a
PIN and a fingerprint enrolled, 2026-11-02: passed. One fingerprint token with
`mc` and `cm` created a credential, and one with `ga` read its output; neither
request waited for a separate touch, and both responses carried UP and UV. The
fingerprint output, the `hmac-secret-mc` output and the PIN output were equal,
and the same salt given as both salts returned equal outputs. Only the PIN
path waited for a touch.

**Result** with the final build, on a YubiKey Bio (`YubiKey FIDO+CCID`, firmware
5.8.0), 2026-11-03: each step's scan was one prompt naming what it covered, and
no touch prompt followed a scan ([Messages and
errors](../interface/messages.md)). With `AGE_FIDO2_RK_UV=pin`, the PIN opened
the file the fingerprint had, and a missed finger was reported with the tries
left. That key forces UV (`alwaysUv`), so `generate --no-uv` was refused before
anything was created.

## no-uv-generate

**Checks** that the user-presence-only assertion `generate` makes for a
`--no-uv` credential yields the same output as one made during a later
decryption.

**If it fails**, `--no-uv` generation cannot print a working recipient and the
option is withdrawn until it can.

**Result**, on the dev key, 2026-10-23: passed. Two touch-only assertions of the
same credential returned the same output, and an assertion with UV returned a
different one.

## silent-hmac

**Checks** whether the dev key returns `hmac-secret` output for assertions with
`up = false`, with and without UV.

**Whatever it finds** is written verbatim into the `--no-uv` warning and the
[threat model](../foundations/threat-model.md).

**Result**, on the dev key, 2026-10-23: an assertion with `up = false` asking for
`hmac-secret` fails with `CTAP2_ERR_UP_REQUIRED`, by credential ID and by
discovery, with and without UV. An assertion with `up = false` and no
`hmac-secret` succeeds. The dev key requires a touch for every `hmac-secret`
output.

## encrypt-prompts

**Checks** that age, rage and sops pass the plugin's messages, PIN requests and
confirmations through while *encrypting* — including `sops edit` on save and
`sops updatekeys` — since only [symmetric recipients](../format/symmetric.md)
prompt then.

**If it fails** for a client, symmetric recipients are documented as unusable
with it, and the plugin's fail-fast error names the client ([Encrypting to a
symmetric credential](../authenticator/encrypt.md)).

**Result**, with a stand-in plugin, 2026-11-01: age 1.3.2 and rage 0.11.4 passed
messages, secret requests and confirmations through, encrypting and decrypting.
sops 3.13.3 passed secret requests and confirmations, but never showed a
message. `sops edit` saves without wrapping the data key again, so saving never
prompts; `sops updatekeys` wraps it again for every recipient, so it prompts.

## two-salt

**Checks** that the dev key returns both outputs when an assertion carries two
`hmac-secret` salts, for every credential of an empty-allow-list assertion.

**If it fails**, every salt costs its own assertion and touch, and
[Decrypting](../authenticator/decrypt.md) changes accordingly.

**Result**, on the dev key, 2026-10-23: passed. Every credential returned a
64-byte output for two salts, whose first half equals the single-salt output.

## windows-no-uv

**Checks** what Windows' WebAuthn API does when asked for a touch-only
credential's `hmac-secret` output on a key with a PIN set: whether it asks the
key with user presence only, or verifies the user anyway.

**If Windows asks with user presence only**, `generate --windows --no-uv` is
allowed again ([Windows](../platforms/windows.md#the-expected-shape)). Until
then it is refused, because a Windows that verifies the user gets the
with-UV secret, which a touch-only credential never uses.

**Result**, on Windows 11 26H2 (build 26300, `webauthn.dll` API version 9) with
the dev key, 2026-11-02: failed, and the refusal stands. With `hmac-secret`
salts present, raw or PRF, Windows fetched a PIN token and attached it to the
request under every user-verification setting, discouraged included, and the key
returned its with-UV output. Without salts, a discouraged request went with user
presence alone. Windows decides this before it sends the credential anything; the
credential (`credProtect` level 1) and the key (`alwaysUv` off) required none of
it.
Read on Linux, the same credential's touch-only output differed from every
output Windows returned, and its with-UV output matched them.

## windows-raw-salt

**Checks** that an ordinary, unprivileged program can pass its own
`hmac-secret` salts through Windows' WebAuthn API to the key unchanged, rather
than hashed as WebAuthn's PRF extension hashes them.

**If it fails**, Windows cannot derive the secrets Linux derives from the fixed
salt or a symmetric stanza's salt, and [Windows](../platforms/windows.md) support
is withdrawn until a way is found.

**Result**, on the same Windows and on Linux, 2026-11-02: passed. An
unprivileged, unsigned, non-elevated program set
`WEBAUTHN_AUTHENTICATOR_HMAC_SECRET_VALUES_FLAG` (`0x00100000`), and Windows
passed its salts through: a raw salt equal to
`SHA-256("WebAuthn PRF" ‖ 0x00 ‖ x)` returned the same output as `x` given as a
PRF input, and every raw output equaled the output the key gave the same salt
on Linux.

## windows-picker

**Checks** what Windows' account picker shows when a key holds several of this
RP's credentials and a request carries an empty allow list: whether it names
each credential, by user name or display name.

**If it does not**, nothing on Windows tells the user which credential a request
wants, and [Windows](../platforms/windows.md#why-it-needs-separate-keys)
drops the "read the dialog" mitigation.

**Result**, on the same Windows with three of the RP's credentials on the dev key,
2026-11-02: the picker names credentials by user name only, never by display
name, and appears only after the PIN and the touch. By then Windows has the
key's answer for every credential, through `getNextAssertion` with no further
touch, and with `hmac-secret` requested, every credential's output, a
Linux-only one included. The event log records each credential's user name and
display name. "Read the dialog" is dropped, and a key holds Windows credentials
or other ones, never both, which is why Windows is deferred until after v1
([Windows](../platforms/windows.md#why-it-needs-separate-keys)).

## fresh-key

**Checks** what a key that has never been set up reports, untouched: the basis
for telling a user to set the key up first.

**Result**, on a new YubiKey Bio, Multi-protocol Edition (firmware 5.8.0),
2026-11-02: `authenticatorGetInfo` reports `FIDO_2_1` and `FIDO_2_3`,
`hmac-secret` and `hmac-secret-mc`, 100 free slots, `uv` false (fingerprint
capable, none enrolled), `clientPin` false, and `alwaysUv` **on**.
getPINRetries answers `CTAP2_ERR_PIN_NOT_SET` rather than a count, and
getUVRetries answers `CTAP2_ERR_INVALID_OPTION`. So `generate` refuses it until
a PIN is set, and refuses `--no-uv` on it while `alwaysUv` stays on
([Generating a credential](../authenticator/generate.md)).
