<!-- SPDX-License-Identifier: CC0-1.0
  -- SPDX-FileContributor: Jaxxen & age-plugin-fido2-rk contributors
  -->

# Testing

Tests come in two kinds with different owners (see
[Repositories](repositories.md)). The **conformance suite** belongs to the
specification and checks any implementation from the outside; passing it is
what conformance means. An implementation's **own tests** check its internals
and are its own business, as long as they exist.

## Conformance: vectors

<!-- provenance pending -->

**RK-eng-24ea0d** — The harness checks every vector black-box: it configures the
mock to return a vector's hmac outputs, runs the implementation, and compares
what the implementation prints and writes — recipients, identities, display
names, stanzas — with the vector. This covers encodings, the rejection of hmac
outputs that are not 32 bytes, platform-set rendering and its consistency with
the flag bits, different recipients for the same hmac output under different
flags, symmetric sealing, and the identity constants.

## Conformance: the contract suite

<!-- provenance pending -->

**RK-eng-8a187b** — One test table checks the authenticator behaviors this book
relies on. It runs against the mock always, against the virtual key in the VM
test, and against a real key in the hardware suite:

- credential protection hiding UV credentials from assertions without UV;
- with-UV and without-UV secrets differing;
- a `--no-uv` credential's generate-time recipient equaling its decrypt-time
  recipient;
- `hmac-secret` output for every credential of a multi-credential assertion;
- two `hmac-secret` salts in one assertion, for every credential returned;
- the same salt given as both salts returning two equal outputs;
- whether `up = false` assertions return `hmac-secret` output;
- a built-in-UV token sparing a separate touch;
- what `user.id`, `user.name` and `displayName` an assertion exposes, with and
  without UV;
- the 256-assertion limit;
- cancellation.

Running one table everywhere is what keeps the mock from drifting away from real
authenticators.

## Conformance: end to end

<!-- provenance pending -->

**RK-eng-331ee2** — The harness runs real `age`, `rage` and `sops` with the
implementation's test build on `PATH` and the mock behind the [test
seam](conformance.md#the-test-seam): generate, encrypt, decrypt with `-j` and no
identity file, multiple credentials, mixed UV, wrong PINs and retry handling,
pinned identities, native recipients, symmetric recipients (encrypting with
prompts, a missing credential, a forged assertion signature refused, altered
flags refused, unequal outputs for one salt refused), a relay detected at
`generate` and the new credential deleted, an altered pinned identity refused,
the touch-only group asked first, the platform refusals, sops encrypt, decrypt
and edit, and every [transcript](../interface/transcripts.md) as a golden file.

**RK-eng-aee684** — The full loop of [Getting
started](../guides/getting-started.md) is one ordered golden test against two
mock keys.

**RK-eng-4a2d8a** — Cancellation is checked through the mock, which records the
CTAPHID traffic it receives: interrupting the plugin while the mock waits for a
touch makes the plugin send `CTAPHID_CANCEL` before closing; touch-selection
cancels every mock key not chosen; killing the plugin's parent with SIGKILL still
gets the mock a cancel; a parent-death signal (SIGUSR1) while the parent lives
is ignored; and SIGTERM always cancels.

## Conformance: no persistence and no leaks

<!-- provenance pending -->

**RK-eng-d185e8** — A canary run makes the mock return hmac outputs containing a
known canary and uses a known canary PIN. Every flow runs with `HOME`, `TMPDIR`,
every `XDG_*` directory and the working directory pointing at empty directories.
The harness asserts that those directories stay empty, and that no standard
output, standard error, debug log or `-o` file contains the canary or any key
derived from it, in raw, hexadecimal, base64 or bech32 form.

**RK-eng-c01f64** — The harness also asserts, from outside the process: that a
sibling process cannot `ptrace` the plugin while it waits on the mock; that `-o`
refuses an existing file without `--force`; and that a release build ignores
`AGE_FIDO2_RK_MOCK`.

**RK-eng-208726** — In the VM test and the hardware suite, a syscall audit
(`strace -f -e trace=%file`) shows no open of a regular file for writing, and no
file creation, other than the `-o` path.

## Conformance: the virtual key

{{#option O-58aedd}}

<!-- provenance pending -->

**RK-eng-5f3967** — A NixOS VM test boots a VM with QEMU's emulated CanoKey
(`canokey-qemu`, through `qemu_test` built with `canokeySupport`) on a USB bus.
It installs the implementation's release build through
`environment.systemPackages` and runs, through the real kernel HID path:
generate, encrypt, decrypt with `-j` and the contract suite; and `generate`
without `--no-attestation`, which must be refused with the credential deleted.

Spike [`canokey`](../reference/spikes.md#canokey) found the emulated CanoKey
behaving as the dev key does in everything above, while approving user presence
itself. Its attestation key is published with the emulator, so its attestation
must never verify. It does not advertise `hmac-secret-mc` and answers at once,
so the one-touch `generate` path, touch timeouts and `CTAPHID_CANCEL` during a
wait stay with the mock suite and the hardware suite. passless was the earlier
plan; it does not advertise `hmac-secret` (spike
[`passless`](../reference/spikes.md#passless)).

## Conformance: hardware

{{#quote Q-90ffde}}

<!-- provenance pending -->

**RK-eng-15f54a** — The hardware suite runs the harness interactively against a
plugged-in YubiKey 5, and against a YubiKey Bio when one is available. It is
never part of a pipeline, because it needs touches. It covers:

- the contract suite;
- two keys: touch-selection, and the PIN sent only to the chosen key;
- pcscd and scdaemon running, with no `FIDO2_TOKEN`: one device listed, and a
  gpg session undisturbed by `devices` or a decryption;
- slot accounting and the full-key error; `delete`; credential protection;
- on a Bio: no "PIN" text in any flow, a missed scan, lockout falling back to
  the PIN, and a credential created with the PIN decrypting by fingerprint;
- the YubiKey 5 transcripts unchanged;
- Ctrl+C at the touch prompt, the fingerprint prompt and touch-selection, with
  the next run served within about a second and no replug; and a parent killed
  with SIGKILL, after which the key is released.

## The implementation's own tests

<!-- provenance pending -->

**RK-eng-4d0afc** — The implementation unit-tests what the harness cannot reach
from outside: the platform rules as pure functions (a credential with a
reserved platform bit treated as foreign, WSL detected from fixture `/proc`
trees), and its identity constants against age's own encoding (the empty
identity equals `plugin.EncodeIdentity("fido2-rk", nil)`).

**RK-eng-0b804b** — The implementation tests its host-security internals: a file
creation after the sandbox is applied fails with `EACCES`; an outbound TCP
connection fails; `PR_GET_DUMPABLE` is 0; secret buffers read as zero after
release; the `memfd_secret` path is taken on a kernel that has it, and the
fallback path works when forced.

**RK-eng-1c4b18** — The implementation fuzzes the recipient, identity and stanza
decoders, `user.id` parsing, crafted age headers, and authenticator responses
from a hostile device (lengths, `user.id`, credential IDs, hmac outputs). Each
target runs for 30 seconds in every pipeline and 10 minutes nightly.
