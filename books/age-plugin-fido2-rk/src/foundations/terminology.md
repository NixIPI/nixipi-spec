<!-- SPDX-License-Identifier: CC0-1.0
  -- SPDX-FileContributor: Jaxxen & age-plugin-fido2-rk contributors
  -->

# Terminology

Terms with a fixed meaning in this book. Where a term comes from CTAP or
WebAuthn it keeps that meaning; the definitions here only add what this plugin
assumes.

| Term | Meaning |
|---|---|
| **authenticator**, **key**, **security key** | A FIDO2 (CTAP2) device such as a YubiKey. "Key" alone means the device, never a cryptographic key. |
| **credential** | A resident FIDO2 credential created by this plugin under its relying party ID. One credential yields exactly one recipient. |
| **resident** / **discoverable** | A credential stored on the authenticator, which an assertion with an empty allow list can find. |
| **RP ID** | The relying party identifier, `age-plugin-fido2-rk`. |
| **hmac output** | The 32-byte `hmac-secret` output for a credential and the fixed salt. Long-term secret material. |
| **UV** | User verification: a PIN or a built-in method such as a fingerprint. |
| **UP** | User presence: a touch, or a fingerprint scan that also proves presence. |
| **UV credential** / **`--no-uv` credential** | A credential whose secret is derived with or without UV. The two are different secrets on the same authenticator. |
| **KEM** | The key encapsulation used by a credential's recipient: `mlkem1024p384` (post-quantum hybrid, the default, "PQ1024"), `mlkem768x25519` (post-quantum hybrid, age's own, "PQ768") or X25519 ("classic"). |
| **recipient** | The public `age1fido2-rk1…` string an encryptor uses. |
| **native recipient** | The same public key printed in plain age form (`age1pq1…` or `age1…`), usable without the plugin. Only `mlkem768x25519` and X25519 credentials have one. |
| **stanza** | One recipient line block in an age file header. |
| **identity** | The `AGE-PLUGIN-FIDO2-RK-1…` string age hands the plugin to decrypt. None of this plugin's identities are secret. |
| **platform set** | The platforms a credential may be used on: `Linux` in v1, later also `Windows` and `macOS`. |
| **flags** | The credential's one-byte property set, stored on the authenticator and copied into its recipient. Its kind field says which KEM it uses, or that it is symmetric. |
| **attestation** | The authenticator's vendor-signed statement, at credential creation, that the credential lives on genuine hardware. |
| **spike** | A short verification against real hardware or real software that a chapter depends on. |
