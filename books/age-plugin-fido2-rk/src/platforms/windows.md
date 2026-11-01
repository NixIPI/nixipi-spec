<!-- SPDX-License-Identifier: CC0-1.0
  -- SPDX-FileContributor: Jaxxen & age-plugin-fido2-rk contributors
  -->

# Windows

**Windows works, but is not recommended, needs a separate credential, and is not
covered by CI.** This chapter says why and what the plugin does there.

## Why it is different

Since Windows 10 1903, programs without administrator rights cannot talk to FIDO
devices over raw HID. They must use the operating system's WebAuthn API,
`webauthn.dll`. That API supports `hmac-secret`, so the cryptography works, but:

- **Windows owns the dialog.** PIN entry, fingerprint scans and choosing a key
  happen in Windows' own interface, so none of the plugin's
  [user-verification](../authenticator/user-verification.md) rules apply.
- **An empty allow list shows Windows' account picker**, which returns one
  credential the user picks — and may offer phone or Windows Hello passkeys
  besides.
- **There is no credential management for external keys.** Listing and deleting
  are done in Windows Settings, or not at all.
- **The secret passes through Windows' WebAuthn service**, outside the plugin's
  process, and none of the Linux [host security](../host/index.md) measures
  exist there: no `memfd_secret`, no Landlock, no non-dumpable mode, no
  `runtime/secret`. The pagefile, hibernation and Windows Error Reporting crash
  dumps can all capture it.

A compromised Windows host during a decryption exposes the long-term secret of
the credential used. Hence a separate credential: a Windows compromise exposes
only what was encrypted to credentials created for Windows.

## Credentials

{{#quote Q-3e01a6}}

<!-- provenance pending -->

**RK-platform-894561** — Windows uses only credentials whose platform set
includes `Windows`, created on Linux with `generate --windows`.

**RK-platform-c6ed91** — `generate --windows` warns that the credential's secret
will be exposed to Windows, explains that files meant for Windows should be
encrypted to this credential only, and prints the credential's pinned identity.

A Windows credential can also be [symmetric](../format/symmetric.md) (`generate
--windows --symmetric`). A Windows compromise then exposes only the files
actually decrypted there, not everything encrypted to the credential. Encrypting
to it needs the key, and happens on Linux, since Windows is decrypt-only.

## The invariant on Windows

Windows offers no way to look at a credential before its secret is returned, so
the plugin must decide from what it already has.

{{#quote Q-3e01a6}}

{{#quote Q-23b6db}}

<!-- provenance pending -->

**RK-platform-cff622** — On Windows the plugin never makes an assertion with an
empty allow list. The empty identity and the native opt-in identity are refused
there, with a hint to use the Windows credential's pinned identity.

**RK-platform-22c9ba** — On Windows the plugin decrypts only with a pinned
identity whose flags include the `Windows` bit, and asks for exactly that
credential. A pinned identity without the bit is refused before any request is
made.

`pinned-identities`, run on Linux, prints the pinned identity of every
credential; the Windows ones are the ones to use there. They are not secret and
suit `SOPS_AGE_KEY` on Windows.

**RK-platform-91da5a** — If, after the response, the returned `user.id` does not
include `Windows` in its platform set — which only a hand-forged identity could
cause — the plugin does not use the output. It wipes its copy as it would any
secret after use, refuses, and reports the event as a violation of the platform
invariant. Nothing on the authenticator or on disk is changed.

## What the plugin cannot enforce

<!-- provenance pending -->

**RK-platform-988898** — Any other Windows software, malware included, can ask
the plugged-in key for any credential through `webauthn.dll`, given the user's
touch and PIN in Windows' dialog. The README and the `generate --windows`
warning state this, with the two mitigations:

- **Read the dialog.** A Windows prompt for a credential whose name contains
  `Age - Linux` (rather than `Age - Win+Linux`) is not this plugin asking.
  Refuse it. The signal holds only while the display name keeps its technical
  details, which is why `generate` recommends keeping them.
- **For full isolation, keep Windows credentials on a separate security key.**

## Scope

<!-- provenance pending -->

**RK-platform-96f4b9** — On Windows the plugin decrypts only: with age, rage,
and sops given the pinned identity. `generate`, `list`, `delete`, `recipients`,
`pinned-identities` and `devices` report that they are Linux-only.

**RK-platform-f56849** — The Windows backend is pure Go, calling `webauthn.dll`
through `golang.org/x/sys/windows`. Cancellation uses
`WebAuthNCancelCurrentOperation`.

`go-ctap/winhello` is a reference for the API, not a dependency.

## Support level

{{#quote Q-3e01a6}}

<!-- provenance pending -->

**RK-platform-7e153c** — Windows has no CI runners and no hardware tests. Linux
CI compiles the `GOOS=windows` build and unit-tests the refusal rules above,
which are pure functions of an identity and a platform.

The concerns on Windows run deeper than any CI would catch, and the Linux CI
already exercises almost everything the two builds share.
