<!-- SPDX-License-Identifier: CC0-1.0
  -- SPDX-FileContributor: Jaxxen & age-plugin-fido2-rk contributors
  -->

# Identities

An identity is the string age hands the plugin when decrypting. **None of this
plugin's identities are secret**: the secret never leaves the authenticator, and
an identity only tells the plugin which credentials to ask for and which stanzas
to claim. They can be committed, put in a shell profile, or set in an
environment variable.

## Encoding

{{#option O-08529e}}

<!-- provenance pending -->

**RK-format-02bfd1** — An identity is the age plugin identity string with HRP
`AGE-PLUGIN-FIDO2-RK-`, whose bech32 data is either empty or begins with a
format version byte `0x01` followed by a kind byte:

| Kind | Name | Further data |
|---|---|---|
| (no data) | Empty identity | — |
| `0x01` | Native opt-in | — |
| `0x02` | Pinned | flags (1 byte), credential ID (rest) |
| `0x03` | Pinned, native opt-in | flags (1 byte), credential ID (rest) |

## The empty identity

<!-- provenance pending -->

**RK-format-74c3d4** — The empty identity is `AGE-PLUGIN-FIDO2-RK-1PE25CT`. It
is exactly what `age -d -j fido2-rk` passes to the plugin.

The string is the bech32 encoding of the HRP with no data. The checksum
computation was validated against the BIP-173 test vectors, and the plugin's
tests assert that it equals age's own encoding of an empty `fido2-rk` identity.

**RK-format-2b671a** — The empty identity claims only `fido2-rk` stanzas. It
never claims a native stanza.

A native stanza looks like one written for any other age key. If the empty
identity claimed them, every file or sops blob encrypted to some other key, such
as each host key in a `.sops.yaml`, would cost a pointless PIN prompt and touch
before being rejected.

**RK-format-8a8222** — The empty identity asks the authenticator for every
credential of this RP (an empty allow list).

## The native opt-in identity

{{#option O-4ffcb2}}

<!-- provenance pending -->

**RK-format-319829** — The native opt-in identity is
`AGE-PLUGIN-FIDO2-RK-1QYQSGJ26WG` (data `0x01 0x01`). It behaves as the empty
identity, and additionally claims native `X25519` and `mlkem768x25519` stanzas,
which it unwraps with a UV assertion.

It is a universal constant like the empty identity, the same for every user and
every key. Choosing it is choosing the cost the empty identity avoids: plain-key
files not meant for this plugin may cost a prompt and a touch before they are
rejected.

## Pinned identities

{{#option O-bdf6f9}}

<!-- provenance pending -->

**RK-format-333fe4** — A pinned identity names one credential. Its flags byte is
a copy of that credential's `user.id` flags, and its credential ID is the
credential's CTAP credential ID. The plugin asks the authenticator for that
credential only (a one-entry allow list).

**RK-format-3013a0** — A pinned identity of kind `0x02` claims `fido2-rk`
stanzas. Kind `0x03` additionally claims native stanzas, and is issued only for
UV credentials that are not symmetric (a symmetric credential has no native
recipient).

Pinned identities are optional on Linux, where they are useful with many keys or
many credentials. They are **required on Windows**, which allows no
empty-allow-list request (see [Windows](../platforms/windows.md)). The copied
flags byte is what lets the Windows rules refuse a Linux-only credential
*before* any request is made.

**RK-format-16235a** — Pinned identities are rederivable from the authenticator:
`pinned-identities` prints one for every credential (see
[Commands](../interface/commands.md)). Losing one loses nothing.

## What identities cannot do

<!-- provenance pending -->

**RK-format-f368d2** — Encrypting *to* an identity (`age -e -i`) is not
supported. The plugin refuses with an error naming the recipient to use instead.

No identity holds key material, so there is nothing to derive a recipient from
without the authenticator, and doing it with the authenticator is what
`recipients` is for.
