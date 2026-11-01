<!-- SPDX-License-Identifier: CC0-1.0
  -- SPDX-FileContributor: Jaxxen & age-plugin-fido2-rk contributors
  -->

# Decrypting

What happens between age handing the plugin a file's stanzas and the plugin
handing back a file key or "no match".

## Claiming stanzas

<!-- provenance pending -->

**RK-ctap-3c7b7b** — The plugin claims a stanza when it is a valid `fido2-rk`
stanza (see [Stanzas](../format/stanzas.md)), or when it is a native `X25519` or
`mlkem768x25519` stanza and the identity opts in to native stanzas (see
[Identities](../format/identities.md)). Unclaimed stanzas never cause an
authenticator request.

**RK-ctap-d1ba88** — Claimed stanzas are grouped by the user verification they
need: `uv` stanzas and native stanzas form the UV group; `up` stanzas form the
UP group. Only groups with at least one stanza are queried.

A file holding only `up` stanzas therefore never asks for a PIN.

## Asking the authenticator

Each group needs one or more `hmac-secret` salts: the fixed
[salt](../format/key-derivation.md#the-salt) if the group has any default or
native stanzas, and the salt of each [symmetric](../format/symmetric.md) stanza.

<!-- provenance pending -->

**RK-ctap-016467** — The plugin requests the group's salts two at a time,
`hmac-secret` accepting up to two salts per assertion. A group with one or two
salts — every file without symmetric stanzas, and most with one — costs one
assertion, and so one touch.

**RK-ctap-89a87b** — For each assertion a group needs, after [device
selection](device-selection.md) and, for the UV group, [user
verification](user-verification.md), the plugin sends an
`authenticatorGetAssertion` with:

- RP ID `age-plugin-fido2-rk`;
- the allow list the identity dictates: empty for the empty and native opt-in
  identities, the one credential for a pinned identity;
- `up = true`, always;
- for the UV group, a pinUvAuthToken with `ga` permission; for the UP group, no
  pinUvAuthParam;
- the `hmac-secret` extension with that assertion's one or two salts;
- clientDataHash `SHA-256("age-plugin-fido2-rk/v1/assert" ‖ 32 random bytes)`.

It collects the remaining credentials with `authenticatorGetNextAssertion`, up
to the limit of 256.

**RK-ctap-26a2cc** — The plugin never sends an assertion with `up = false`.

Pending spike [`multi-hmac`](../reference/spikes.md#multi-hmac): the one-touch
design rests on the authenticator returning an `hmac-secret` output for *every*
credential of an empty-allow-list assertion, including those fetched with
`authenticatorGetNextAssertion`. If it returns one only for the first, each
further credential costs a touch, and this chapter changes.

## Using what comes back

<!-- provenance pending -->

**RK-ctap-8f8ff4** — For each returned credential the plugin validates its
`user.id` (see [Credentials](../format/credentials.md)) and its hmac output
lengths, and skips it if either is invalid. For a default credential it derives
the key from the fixed-salt output and tries it against the group's default and
native stanzas. For a symmetric credential it derives each stanza's wrapping key
from the output under that stanza's salt and tries it against that stanza alone.

**RK-ctap-4ecb74** — The first stanza that unwraps yields the file key, which
the plugin returns to age. Every derived key and hmac output is wiped as soon as
it has been tried (see [Memory](../host/memory.md)).

**RK-ctap-62b8f2** — If no claimed stanza unwraps, the plugin reports no match,
and age moves on to its other identities. The plugin adds one diagnostic line
naming the device it asked.

**RK-ctap-4e1145** — If a `up` stanza cannot be unwrapped and the device's
`alwaysUv` option is on, the diagnostic names `alwaysUv` as the probable cause
(see [Generating a credential](generate.md#the-alwaysuv-hazard)).

## What a decryption reveals

A UV-group assertion returns every UV credential on the key and also every
`--no-uv` credential, but a `--no-uv` credential's output under UV is the wrong
secret for it, so it simply fails to unwrap anything. The reverse — a UP-group
assertion — cannot see UV credentials at all, because of `credProtect = 3`.

<!-- provenance pending -->

**RK-ctap-46a332** — On Windows, decryption follows the stricter rules of
[Windows](../platforms/windows.md), which forbid the empty allow list.
