<!-- SPDX-License-Identifier: CC0-1.0
  -- SPDX-FileContributor: Jaxxen & age-plugin-fido2-rk contributors
  -->

# Accepted costs

Consequences of v1's design that are known and accepted.

- **For a default credential, the hmac output is a long-term secret on the host
  at every decryption.** The price of encrypting without the key. Mitigated by
  [host security](../host/index.md) and [platform
  sets](../platforms/platform-sets.md), not eliminated. The opt-in [symmetric
  credentials](../format/symmetric.md), with a fresh secret per file, limit a
  compromised host to the files actually decrypted or encrypted on it, at the
  cost of every encryption needing the key and there being no public recipient.
- **A symmetric credential prompts at every encryption,** including every save
  in `sops edit` and every `sops updatekeys`, and nobody else can encrypt to it.
- **A prompt and a touch per foreign blob.** Unlinkable stanzas cannot say which
  credential they are for, so a blob for another `fido2-rk` credential costs a
  prompt before it is rejected. With two keys in one `.sops.yaml`, a decryption
  with only the backup plugged in prompts twice.
- **Two touches for some operations.** `--no-uv` generation, generation on keys
  without `hmac-secret-mc`, and `recipients` on a key holding both kinds of
  credential.
- **No attestation for rederived recipients.** CTAP cannot re-attest; equality
  with a recipient the user already keeps is the anchor
  ([Anchoring](../attestation/anchoring.md)).
- **Readable flags.** A recipient reveals whether its credential needs UV, its
  platforms, its KEM and whether it was attested.
- **Native opt-in prompts.** The native opt-in identity may prompt for files
  encrypted to unrelated plain age keys.
- **Long recipients.** A post-quantum recipient is about 2,000 characters.
  Fingerprints make them comparable; nothing makes them short.
- **Windows' weaker guarantees**, accepted for a separate, explicitly created
  credential ([Windows](../platforms/windows.md)).
