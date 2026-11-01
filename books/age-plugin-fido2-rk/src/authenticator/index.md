<!-- SPDX-License-Identifier: CC0-1.0
  -- SPDX-FileContributor: Jaxxen & age-plugin-fido2-rk contributors
  -->

# Authenticator

How the plugin talks to a security key: the client it speaks CTAP2 through, how
it finds the right device, how it obtains user verification, the two flows that
matter (creating a credential and decrypting), the management commands, and what
happens when any of it is interrupted.

- [The CTAP2 client](ctap-client.md)
- [Device selection](device-selection.md)
- [User verification](user-verification.md)
- [Generating a credential](generate.md)
- [Decrypting](decrypt.md)
- [Encrypting to a symmetric credential](encrypt.md)
- [Credential management](credential-management.md)
- [Cancellation and robustness](cancellation.md)
