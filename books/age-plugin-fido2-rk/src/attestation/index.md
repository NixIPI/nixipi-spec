<!-- SPDX-License-Identifier: CC0-1.0
  -- SPDX-FileContributor: Jaxxen & age-plugin-fido2-rk contributors
  -->

# Attestation

A fake "FIDO key" — a BadUSB device, malicious firmware — could answer
`generate` with a secret its maker knows, and everything encrypted to the
resulting recipient would be theirs. Attestation is the authenticator vendor's
signed statement that a credential was created by genuine hardware.

## What attestation can and cannot do

Researched against WebAuthn Level 3 and CTAP 2.2:

1. **An attestation statement exists only in the makeCredential response.**
   Assertions never carry one; the AT flag is forbidden in them. CTAP cannot
   re-attest an existing credential.
2. Verifying one needs the attestation signature and certificate chain, the
   exact signed bytes (authenticator data and clientDataHash), and the vendor's
   root certificate.
3. Tying it to *this plugin's* secret needs either the `hmac-secret-mc` output
   inside the attested authenticator data, or an assertion signed by the
   attested credential key.

So attesting at `generate` needs nothing stored. Attesting a recipient *later*
would need the creation-time evidence kept somewhere — on the authenticator, or
in a file — or a fresh check that cannot be bound to the credential. The plugin
does neither: it attests at `generate`, and afterwards the recipient the user
already keeps is the anchor.

- [Verification](verification.md) — the check itself and the trust anchors.
- [Policy](policy.md) — on by default, never a silent downgrade.
- [Anchoring rederived recipients](anchoring.md) — how a recipient rederived
  later is matched back to the attested one.
