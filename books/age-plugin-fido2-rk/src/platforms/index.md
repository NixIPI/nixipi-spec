<!-- SPDX-License-Identifier: CC0-1.0
  -- SPDX-FileContributor: Jaxxen & age-plugin-fido2-rk contributors
  -->

# Platforms

Linux is the platform this plugin is built for, and the only one with the full
guarantees of [Host security](../host/index.md). Windows works, with narrower
guarantees and separate credentials. macOS is planned without a date.

| Platform | Support | Credentials | CI |
|---|---|---|---|
| Linux x86_64 | full | every credential | tested |
| Linux aarch64 | best effort | every credential | built, untested |
| Windows | works, not recommended | `Windows+Linux` only | compiled, untested |
| macOS | future | `macOS+…` (reserved) | — |

- [Platform sets](platform-sets.md) — how a credential records where it may be
  used, and the invariant that follows.
- [Linux](linux.md)
- [Windows](windows.md)
- [macOS](macos.md)
