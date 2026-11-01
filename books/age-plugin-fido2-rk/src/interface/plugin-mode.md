<!-- SPDX-License-Identifier: CC0-1.0
  -- SPDX-FileContributor: Jaxxen & age-plugin-fido2-rk contributors
  -->

# Plugin mode

{{#option O-ad2bb2}}

<!-- provenance pending -->

**RK-cli-38514c** — Plugin mode is implemented with age's Go plugin framework,
`filippo.io/age/plugin` (age 1.3 or later): `plugin.New("fido2-rk")`, recipient
and identity handlers, and `Main`.

The framework implements the plugin protocol's state machines, so the plugin
does not; it supplies recipients, identities and the wrap and unwrap logic.

**RK-cli-a932fe** — In plugin mode the plugin writes nothing to standard output
except the protocol. All messages go to standard error or through the protocol's
display commands.

## Talking to the user

<!-- provenance pending -->

**RK-cli-f2ea88** — In plugin mode, the plugin informs the user with the
framework's `DisplayMessage`, asks for the PIN with `RequestValue` marked
secret, and asks for confirmation with `Confirm`.

age prefixes displayed messages with the plugin's name, so a message reads, for
example, `age: fido2-rk: touch your key…`. The exact prefix is age's; the
[transcripts](transcripts.md) normalize it.

**RK-cli-21e143** — Messages tell the user what the key is waiting for *before*
it starts waiting: "touch your key…" is shown before the request that needs the
touch is sent.

## Recipients and labels

<!-- provenance pending -->

**RK-cli-4f2e0c** — The plugin's post-quantum and symmetric recipients implement
`age.RecipientWithLabels` and return `postquantum`, so the framework enforces
label consistency across the recipients of one file.

## Encrypting to an identity

<!-- provenance pending -->

**RK-cli-e84254** — Encrypting to one of the plugin's identities is refused with
an error that names `recipients` as the way to obtain the recipient (see
[Identities](../format/identities.md#what-identities-cannot-do)).
