<!-- SPDX-License-Identifier: CC0-1.0
  -- SPDX-FileContributor: Jaxxen & age-plugin-fido2-rk contributors
  -->

# Encrypting to a symmetric credential

Encrypting to a default recipient needs no authenticator at all. Encrypting to a
[symmetric credential](../format/symmetric.md) does: this chapter is the flow
the plugin runs when age, rage or sops hands it a symmetric recipient to wrap a
file key for.

## The flow

{{#option O-ea5867}}

<!-- provenance pending -->

**RK-ctap-9d3d7c** — To wrap a file key for a symmetric recipient, the plugin:

1. checks that the recipient's platform set includes the platform it is running
   on, and refuses before any device call otherwise (see [Platform
   sets](../platforms/platform-sets.md));
2. selects the device (see [Device selection](device-selection.md)), choosing
   among several by touch;
3. obtains user verification with `ga` permission if the recipient's flags
   require it (see [User verification](user-verification.md));
4. draws a fresh 32-byte salt and sends `authenticatorGetAssertion` naming
   exactly the recipient's credential, with `up = true`, `hmac-secret` with that
   salt as both of its salts, and a random clientDataHash;
5. verifies the assertion as [Binding at
   encryption](../format/symmetric.md#binding-at-encryption) requires, and
   checks that the returned `user.id` is valid and that its flags byte equals
   the recipient's, refusing an altered recipient as tampered;
6. derives the wrapping key, seals the file key, and returns the stanza;
7. wipes the hmac output and the wrapping key.

**RK-ctap-8fbb72** — If the selected authenticator does not hold the recipient's
credential, the plugin fails with an error naming the credential's label (or
credential-ID prefix) and the device it asked, and a hint to plug in the key
that holds it.

**RK-ctap-21a987** — If the assertion's signature does not verify under the
recipient's credential public key, the plugin refuses, wipes the output, and
reports a possible rogue device. Nothing is encrypted.

**RK-ctap-b67c70** — One encryption to several symmetric recipients on the same
authenticator asks for one touch per recipient: each needs its own salt and
names its own credential.

For UV recipients, each after the first also needs a fresh token, and so asks
for the PIN or a fingerprint again (see [User
verification](user-verification.md#tokens)). age 1.3.2 starts the plugin once
per recipient, so there each recipient asks in its own process anyway; rage
0.11.4 serves them all from one.

## Prompts during encryption

Every other path in this plugin prompts only while *decrypting*. Encrypting to a
symmetric recipient prompts while *encrypting*, which age, rage and sops must
pass through to the user.

<!-- provenance pending -->

**RK-ctap-195fa5** — The plugin uses the same display, PIN and confirmation
requests during encryption as during decryption. When the client cannot carry a
prompt the plugin needs, it fails immediately with an error saying symmetric
recipients need a client that supports plugin prompts during encryption.

Spike [`encrypt-prompts`](../reference/spikes.md#encrypt-prompts) found age
1.3.2 and rage 0.11.4 passing the plugin's messages, PIN requests and
confirmations through while encrypting, and sops 3.13.3 passing PIN requests and
confirmations but no messages.

## Cancellation

<!-- provenance pending -->

**RK-ctap-830c3d** — Encryption is cancellable exactly as decryption is (see
[Cancellation and robustness](cancellation.md)), and a canceled encryption
produces no stanza.
