<!-- SPDX-License-Identifier: CC0-1.0
  -- SPDX-FileContributor: Jaxxen & age-plugin-fido2-rk contributors
  -->

# Conformance

The conformance suite is the specification in executable form. It lives in the
specification repository, is versioned with the book, and checks any
implementation from the outside, as a black box.

## What the suite contains

<!-- provenance pending -->

**RK-eng-573865** — The conformance suite consists of:

- **test vectors** in `testdata/vectors/*.json`, produced by a generator in the
  NixIPI spec;
- **golden transcripts** in `testdata/transcripts/`, one per transcript in
  [Transcripts](../interface/transcripts.md), plus [Getting
  started](../guides/getting-started.md);
- **a mock authenticator** that speaks CTAP2 over the [test
  seam](#the-test-seam);
- **a harness** that runs the implementation's binaries under real age, rage and
  sops against the mock, and checks vectors, transcripts, interoperability and
  the [no-persistence](../host/no-persistence.md) guarantees;
- **the contract suite**, which checks the authenticator behaviors this book
  relies on against the mock, the virtual key and real hardware, so that the
  mock cannot drift from reality;
- **the virtual-key VM test** and the interactive **hardware suite**.

The specification repository's flake exports each of these, so an
implementation's pipeline runs them from its pinned input.

## Test vectors

<!-- provenance pending -->

**RK-eng-6b57db** — The vector generator computes every vector from this book's
definitions alone: the salt, HKDF derivations, bech32 encodings, `user.id` and
display-name encodings, platform-set rendering, symmetric sealing, and the
identity constants. Where a value needs an age primitive — the ML-KEM public key
from a seed, for instance — the generator obtains it from a pinned `age` binary
(`age-keygen -y` on the derived identity string). Where it needs `mlkem1024p384`
— the HPKE key pair from a seed, and the sealed stanza — it obtains it from an
HPKE implementation pinned by the NixIPI spec's flake. Never from an
implementation.

**RK-eng-639f37** — Vectors are frozen with the format (see
[Versioning](../format/versioning.md)). The specification's pipeline regenerates
them and fails if they differ from the committed files.

## The test seam

The harness cannot plug in a security key, so implementations expose one
narrow, specified seam in their test builds.

{{#option O-55e33b}}

<!-- provenance pending -->

**RK-eng-688b10** — A test build of an implementation, and only a test build,
reads `AGE_FIDO2_RK_MOCK`: a colon-separated list of Unix socket paths. When it
is set, the implementation enumerates exactly those sockets as its devices,
consults no hidraw device, and treats each socket as one authenticator.

**RK-eng-6df931** — Each socket is a `SOCK_SEQPACKET` connection carrying CTAPHID
exactly as hidraw does: every packet is one 64-byte HID report, without a report
ID, in either direction. Channel allocation, keepalives, cancellation and errors
behave as on hidraw. The implementation runs its real CTAPHID framing and CTAP
code over the socket; only the device is replaced.

**RK-eng-82ee2e** — Over the seam, a device's display name is `mock
authenticator (<socket path>)`. Everything else the implementation learns about
a mock device — capabilities, AAGUID, firmware — it learns through CTAP, as from
real hardware.

How the harness configures the mock — its credentials, PIN, fingerprint state,
user presence and injected failures — is between the harness and the mock, not
part of any implementation's interface.

**RK-eng-382e86** — Release builds ignore `AGE_FIDO2_RK_MOCK`, and the suite
checks that they do (see [Process
hardening](../host/process-hardening.md#test-only-code)).

## What an implementation provides

<!-- provenance pending -->

**RK-eng-3e2027** — To be checked, an implementation's flake provides two
packages: its release build as `packages.<system>.default`, and a test build
that honors the test seam as `packages.<system>.test`. The harness takes both as
inputs and needs nothing else from the implementation.

## Hardware

<!-- provenance pending -->

**RK-eng-1476a0** — The hardware suite drives the same harness against a real
security key instead of the mock, interactively, and is never part of a pipeline
(see [Testing](testing.md#conformance-hardware)).
