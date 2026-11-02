<!-- SPDX-License-Identifier: CC0-1.0
  -- SPDX-FileContributor: Jaxxen & age-plugin-fido2-rk contributors
  -->

# macOS

Planned, with no date. Nothing in v1 runs on macOS; this chapter records what is
reserved so that adding it reshapes nothing.

{{#quote Q-4006d3}}

{{#option O-17e099}}

<!-- provenance pending -->

**RK-platform-750b00** — Flag bit 3 and the platform-set member `macOS` are
reserved for macOS. v1 never sets them and treats a credential that has bit 3
set as foreign.

Every combination is covered by construction, because the platform set is
rendered from the bits: `macOS+Linux` and `macOS+Windows+Linux` need no further
reservation (see [Credentials](../format/credentials.md#platform-set)).

The expected shape, recorded so the reservation can be judged:

- **Transport**: IOKit HID, called through `ebitengine/purego`, which reaches
  system frameworks from pure Go without a C compiler and so keeps
  `CGO_ENABLED=0`. Unlike Windows, macOS lets ordinary programs open FIDO HID
  devices.
- **The invariant**: with full CTAP available, the plugin can filter before any
  secret is requested. One token with `cm` and `ga` permissions lists the
  credentials without a touch, keeps those whose set includes `macOS`, then
  makes an assertion naming only those.
- **Host security**: `mlock` and best-effort wiping only; no Landlock or
  `memfd_secret`. That is why macOS credentials would be an explicit opt-in,
  like Windows ones.
- **Label budget**: unchanged. The 25-byte budget was computed from the longest
  suffix macOS can produce, ` - Age - mac+Win+Linux - X25519 - no-UV`, so labels
  that fit today fit then.
