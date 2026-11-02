<!-- SPDX-License-Identifier: CC0-1.0
  -- SPDX-FileContributor: Jaxxen & age-plugin-fido2-rk contributors
  -->

# Goals and non-goals

## The problem

[age-plugin-fido2-hmac](https://github.com/olastor/age-plugin-fido2-hmac)
(called *-hmac* in this book) derives age keys from the FIDO2 `hmac-secret`
extension using **non-discoverable** credentials. A non-discoverable credential
cannot be found by asking the key; the client has to present its credential ID.
So -hmac must keep that ID somewhere: either in an identity file the user
carries around, or in every encrypted file's header.

A **resident** (discoverable) credential lives on the key. A CTAP2 assertion
with an empty allow list returns every resident credential for the relying
party, together with each one's `hmac-secret` output, in a single touch. Nothing
needs to be carried.

## Goals

{{#quote Q-efe825}}

{{#quote Q-6f67cc}}

{{#quote Q-4bd70a}}

{{#quote Q-6da8d6}}

{{#quote Q-e1df64}}

{{#quote Q-24a03d}}

{{#option O-fbd5f6}}

<!-- provenance pending -->

**RK-model-e89fd1** — Decryption requires no identity file. `age -d -j fido2-rk`
decrypts any file encrypted to any of this plugin's credentials on the connected
key.

**RK-model-712991** — Encryption requires no security key, by default. A default
recipient is a public key; encrypting to it is ordinary public-key age
encryption. The opt-in [symmetric credentials](../format/symmetric.md) trade
this away for per-file secrets.

**RK-model-533874** — Recipients are post-quantum hybrid by default:
`mlkem1024p384`, through Go's `crypto/hpke`. `mlkem768x25519`, age's own
post-quantum type, and classic X25519 are explicit, per-credential opt-ins.

A file's security is capped at 128 bits by age's 16-byte file key, whatever the
recipients' KEMs. `mlkem1024p384` buys margin at the KEM itself, against
cryptanalysis of ML-KEM-768 or X25519, at a cost of 449 more public-key bytes.

**RK-model-1b8537** — Every recipient can be rederived from the security key
alone. Losing every file on the host loses nothing that the key does not hold.

**RK-model-460254** — A single physical key is listed once, without
configuration. The plugin never requires `FIDO2_TOKEN` or any other setting to
choose between two views of the same device.

This fixes the first of two -hmac bugs: a YubiKey with its CCID interface
enabled appears both as `/dev/hidrawN` and as a PC/SC reader, and -hmac cannot
tell them apart.

**RK-model-36eb3c** — Interrupting the plugin (Ctrl+C, SIGTERM, the parent
dying) releases the security key immediately. The key is usable by the next
request without waiting for a timeout and without being replugged.

This fixes the second -hmac bug: a request interrupted while the key waits for a
touch leaves the key waiting until its own timeout.

**RK-model-7789bf** — The plugin writes nothing to disk unless the user names an
output file, and never writes secret material anywhere. [No
persistence](../host/no-persistence.md) makes this precise.

## Non-goals

These are out of scope for v1. [Deferred](../roadmap/deferred.md) records the
ones that may return.

- **Passkey managers.** KeePassXC (2.7.12 at the time of writing) exposes
  passkeys only through its browser-extension protocol; it is not a CTAP-HID
  device and has no `hmac-secret`/PRF support (keepassxc#11920, #13039).
  1Password, Bitwarden, iCloud Keychain and Google Password Manager are
  reachable only through browser or operating-system WebAuthn APIs or the hybrid
  (phone/QR) transport. None of these are reachable by a command-line plugin.
- **NFC and PC/SC readers.** v1 speaks USB HID only.
- **Caching.** Every decryption costs a touch, plus user verification when the
  credential requires it. A caching agent would trade away exactly what user
  verification buys.
- **Unattended decryption at boot**, such as sops-nix activation. There is no
  one to touch the key.
- **Android.** This plugin is the *reference* for a separate Android age app,
  not a component of it; the app defines its own recipient types and flows.
