<!-- SPDX-License-Identifier: CC0-1.0
  -- SPDX-FileContributor: Jaxxen & age-plugin-fido2-rk contributors
  -->

# Constants

Every fixed value the format and the protocol use. The chapters linked in the
last column are normative; this table collects them for implementers.

| Name | Value | Defined in |
|---|---|---|
| RP ID | `age-plugin-fido2-rk` | [Credentials](../format/credentials.md#relying-party) |
| RP name | `age-plugin-fido2-rk` | [Credentials](../format/credentials.md#relying-party) |
| Plugin name | `fido2-rk` (binary `age-plugin-fido2-rk`) | [Plugin mode](../interface/plugin-mode.md) |
| Recipient HRP | `age1fido2-rk` | [Recipients](../format/recipients.md#encoding) |
| Identity HRP | `AGE-PLUGIN-FIDO2-RK-` | [Identities](../format/identities.md#encoding) |
| Empty identity | `AGE-PLUGIN-FIDO2-RK-1PE25CT` | [Identities](../format/identities.md#the-empty-identity) |
| Native opt-in identity | `AGE-PLUGIN-FIDO2-RK-1QYQSGJ26WG` (data `01 01`) | [Identities](../format/identities.md#the-native-opt-in-identity) |
| Format version byte | `0x01` (`user.id`, recipient, identity) | [Versioning](../format/versioning.md) |
| Stanza type | `fido2-rk` | [Stanzas](../format/stanzas.md#encoding) |
| Stanza version argument | `1` | [Stanzas](../format/stanzas.md#encoding) |
| Stanza UV argument | `uv` or `up` | [Stanzas](../format/stanzas.md#encoding) |
| hmac-secret salt | `SHA-256("age-plugin-fido2-rk/v1/salt")` | [Key derivation](../format/key-derivation.md#the-salt) |
| mlkem1024p384 HKDF info | `"age-plugin-fido2-rk/v1/mlkem1024p384/flags=<hh>"` (flags as two lowercase hex digits) | [Key derivation](../format/key-derivation.md#derivation) |
| mlkem1024p384 HPKE suite | KEM `0x0051` (ML-KEM-1024 with P-384), KDF HKDF-SHA384, AEAD AES-256-GCM, base mode | [Stanzas](../format/stanzas.md#encoding) |
| mlkem1024p384 HPKE info | `"age-plugin-fido2-rk/v1/mlkem1024p384/file-key"` | [Stanzas](../format/stanzas.md#encoding) |
| mlkem768x25519 HKDF info | `"age-plugin-fido2-rk/v1/mlkem768x25519/flags=<hh>"` | [Key derivation](../format/key-derivation.md#derivation) |
| X25519 HKDF info | `"age-plugin-fido2-rk/v1/x25519/flags=<hh>"` | [Key derivation](../format/key-derivation.md#derivation) |
| makeCredential clientDataHash | `SHA-256("age-plugin-fido2-rk/v1/attest" ‖ user.id)` | [Policy](../attestation/policy.md#replay) |
| getAssertion clientDataHash | `SHA-256("age-plugin-fido2-rk/v1/assert" ‖ 32 random bytes)` | [Decrypting](../authenticator/decrypt.md#asking-the-authenticator) |
| Flag bit 0 (`0x01`) | UV required | [Credentials](../format/credentials.md#flags) |
| Flag bit 1 (`0x02`) | attested | [Credentials](../format/credentials.md#flags) |
| Flag bit 2 (`0x04`) | `Windows` (reserved) | [Windows](../platforms/windows.md) |
| Flag bit 3 (`0x08`) | `macOS` (reserved) | [macOS](../platforms/macos.md) |
| Flag bits 4–5 (`0x30`) | kind: `0x00` mlkem1024p384, `0x10` mlkem768x25519, `0x20` X25519, `0x30` symmetric | [Credentials](../format/credentials.md#flags) |
| Flag bits 6–7 | reserved, zero | [Credentials](../format/credentials.md#flags) |
| Symmetric HKDF info | `"age-plugin-fido2-rk/v1/symmetric/flags=<hh>"` | [Symmetric credentials](../format/symmetric.md#derivation) |
| Symmetric stanza | `-> fido2-rk 1 <uv\|up> sym <salt>`, 32-byte ChaCha20-Poly1305 body, all-zero nonce | [Symmetric credentials](../format/symmetric.md#the-stanza) |
| Symmetric recipient algorithm byte | `0x01` ES256, `0x02` EdDSA, `0x03` ES384 | [Symmetric credentials](../format/symmetric.md#the-recipient) |
| Platform-set order | `macOS`, `Windows`, `Linux` | [Credentials](../format/credentials.md#platform-set) |
| Recipient label (both post-quantum kinds and symmetric) | `postquantum` | [Recipients](../format/recipients.md#labels) |
| Fingerprint | `fp:` + first 16 bytes of SHA-256(recipient) as 8 groups of 4 lowercase hex digits | [Recipients](../format/recipients.md#fingerprint) |
| Display name | `[<label> - ]Age - Linux - <PQ1024\|PQ768\|X25519\|Sym>[ - no-UV]` | [Credentials](../format/credentials.md#userdisplayname) |
| Display-name limit | 64 bytes | [Credentials](../format/credentials.md#userdisplayname) |
| Label limit | 25 bytes, optional | [Credentials](../format/credentials.md#username) |
| `user.id` layout | version, flags, 14 random bytes, creation day (2 bytes), platform set | [Credentials](../format/credentials.md#userid) |
| pubKeyCredParams | ES256 (−7), EdDSA (−8), ES384 (−35) | [Credentials](../format/credentials.md#creation-parameters) |
| credProtect | 3 for UV credentials, 1 for `--no-uv` | [Credentials](../format/credentials.md#creation-parameters) |
| Assertion limit | 256 per request | [The CTAP2 client](../authenticator/ctap-client.md#hostile-authenticators) |
| Default timeout | 30 seconds (`<n>s`, `<n>m`, or bare seconds) | [Cancellation](../authenticator/cancellation.md#timeouts-and-busy-keys) |
| Busy retry window | about 3 seconds | [Cancellation](../authenticator/cancellation.md#timeouts-and-busy-keys) |
| PIN prompts per run | at most 2 | [User verification](../authenticator/user-verification.md#pin-safety) |
| PIN confirmation threshold | 3 or fewer retries left | [User verification](../authenticator/user-verification.md#pin-safety) |
| Exit codes | 0 ok, 1 error, 2 usage, 130 canceled | [Environment](../interface/environment.md#exit-codes) |
