<!-- SPDX-License-Identifier: CC0-1.0
  -- SPDX-FileContributor: Jaxxen & age-plugin-fido2-rk contributors
  -->

# Deferred

| Item | Why deferred | What would bring it back |
|---|---|---|
| **Windows** | its credentials need keys separate from Linux's: one PIN and touch through Windows' dialog can return every credential on the key | the author's decision; bit 2 is reserved and the research recorded ([Windows](../platforms/windows.md)) |
| **macOS** | no date set | the author's decision; the slot is reserved ([macOS](../platforms/macos.md)) |
| **NFC and PC/SC readers** | v1 is USB HID only, which also removes the duplicate-device and scdaemon problems by construction | a user with an NFC reader; a pure-Go pcscd client and the CTAP-over-APDU framing, behind the existing `Transport` interface |
| **CTAP 2.1-PRE keys** | they need the preview command set and PIN protocol 1 | a user with such a key ([The CTAP2 client](../authenticator/ctap-client.md)) |
| **FIDO MDS3** | needs network, freshness and a cache, against the no-persistence rules | an offline, pinned, reviewed snapshot mechanism that fits those rules |
| **A `pinentry` fallback** | age's and sops's terminal prompts suffice for v1 | PIN entry where neither can prompt |
| **A caching agent** | it would trade away what user verification buys | only ever as an explicit opt-in |
| **Several keys per credential (`--context`)** | one credential, one recipient keeps policy and compromise aligned ([Credentials](../format/credentials.md#flags)) | a need for unlinkable per-project recipients under one policy; HKDF domain separation already allows it without breaking anything |
| **ARM CI** | no ARM hardware | ARM users; Graviton spot runners in `nixipi/ci-infra` |
| **Cloud CI runners** | the author's machine suffices with one committer | `nixipi/ci-infra`: AWS spot instances, scaled to zero, `c8i` with nested virtualization for the VM test, an S3 Nix binary cache, shared by every NixIPI project (about $8–11 a month estimated in October 2026) |
| **Upstream age requests** | not ours to ship | age accepting a PIN and a hybrid seed as byte slices, which would remove the last Go-heap copies ([Memory](../host/memory.md#go-heap-copies)) |
