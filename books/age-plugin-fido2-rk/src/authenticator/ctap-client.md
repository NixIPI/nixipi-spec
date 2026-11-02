<!-- SPDX-License-Identifier: CC0-1.0
  -- SPDX-FileContributor: Jaxxen & age-plugin-fido2-rk contributors
  -->

# The CTAP2 client

## Pure Go

{{#quote Q-5269c6}}

<!-- provenance pending -->

**RK-ctap-10901c** — The plugin is written in Go and built with `CGO_ENABLED=0`.
It links no C library and contains no C or Rust code.

Everything native the plugin needs is a Linux system call reachable through
`golang.org/x/sys/unix`: hidraw I/O, `memfd_secret`, `prctl`, `mlock`, Landlock.
That buys:

- cancellation without calling into C from another thread, because the plugin
  owns the read loop (see [Cancellation](cancellation.md));
- no C heap holding a PIN or an hmac output (see [Memory](../host/memory.md));
- Landlock applied to every thread with Go's own all-threads system call, which
  is unavailable once cgo is linked;
- a static binary: release binaries are simple, `go install` needs no system
  libraries, and a cross-build costs nothing.

## Our own minimal client

{{#option O-a7f5ad}}

{{#option O-3ddcbb}}

<!-- provenance pending -->

**RK-ctap-903519** — The plugin implements its own CTAP2 client, limited to what
this book uses. It does not depend on libfido2 or on a third-party Go CTAP
library.

Pure-Go CTAP libraries exist — `telesma-app/ctap` (broad, CTAP 2.0–2.3,
Apache-2.0, but pre-1.0 with breaking changes and a large surface of BLE,
Windows and NFC code) and `tpyle/gohmacsecret` (narrow: hidraw, PIN protocol 2,
`hmac-secret`) — and libfido2's source documents authenticator edge cases. They
are references for this implementation, not dependencies of it. A small client
that does exactly what this book needs is a smaller supply chain for a security
tool than a large, fast-moving one.

**RK-ctap-70a021** — The client implements these CTAP2 commands and no others:

| Command | Used for |
|---|---|
| `authenticatorGetInfo` (0x04) | capabilities, options, AAGUID, firmware, free slots |
| `authenticatorClientPIN` (0x06) | `getPINRetries`, `getUVRetries`, `getKeyAgreement`, `getPinUvAuthTokenUsingPinWithPermissions`, `getPinUvAuthTokenUsingUvWithPermissions` |
| `authenticatorMakeCredential` (0x01) | `generate` |
| `authenticatorGetAssertion` (0x02), `authenticatorGetNextAssertion` (0x08) | decrypting, `recipients`, `pinned-identities`, the `--no-uv` generate step |
| `authenticatorCredentialManagement` (0x0A) | enumerating and deleting this RP's credentials |
| `authenticatorSelection` (0x0B) | choosing among several keys |

**RK-ctap-8b0409** — The client implements the `hmac-secret`, `hmac-secret-mc`
and `credProtect` extensions, and no others.

**RK-ctap-3c31f1** — The client uses PIN/UV auth protocol 2 only, and requires
an authenticator that reports `FIDO_2_1` among its versions. An authenticator
that does not is rejected during [device selection](device-selection.md) with
that reason.

CTAP 2.1 is where credential protection, credential management and permission
tokens became standard; the design needs all three. The dev key (firmware 5.8.0)
reports `FIDO_2_1` and newer. Older YubiKeys that report only `FIDO_2_1_PRE`
would need the preview command set and PIN protocol 1; v1 rejects them rather
than carry that code (see [Deferred](../roadmap/deferred.md)).

**RK-ctap-d7934d** — CBOR is encoded in CTAP2 canonical form and decoded
strictly, with `fxamacker/cbor`. A response that fails strict decoding is an
error, not a best-effort parse.

## Transport

<!-- provenance pending -->

**RK-ctap-d8214c** — The client separates CTAP command logic from transport
behind a `Transport` interface that sends one CTAP request and returns one
response, honoring a cancellation context. v1 has one transport: CTAPHID over
Linux `/dev/hidraw*`.

CTAPHID framing — `INIT`, `CBOR`, `CANCEL`, `KEEPALIVE`, `ERROR` on a channel
allocated per open — is the transport's job. Keeping it behind an interface
costs nothing now, and it is what a future Windows backend, PC/SC or NFC
transport, or a port to another codebase plugs into.

**RK-ctap-a3a3c3** — The client never sends a request larger than the
authenticator's reported `maxMsgSize`.

## Hostile authenticators

A device that speaks CTAP is not necessarily an honest one.

<!-- provenance pending -->

**RK-ctap-d6f307** — Every authenticator response is length-checked and
type-checked before use. Malformed responses are errors; no response can cause
an unbounded loop, an unbounded allocation, or a panic.

**RK-ctap-8b9843** — The plugin requests at most 256 assertions from one
`authenticatorGetAssertion`, however many credentials the authenticator claims
to hold.
