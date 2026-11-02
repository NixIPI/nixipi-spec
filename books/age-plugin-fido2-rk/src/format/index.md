<!-- SPDX-License-Identifier: CC0-1.0
  -- SPDX-FileContributor: Jaxxen & age-plugin-fido2-rk contributors
  -->

# Format

Every byte the plugin writes that outlives the process: the metadata stored with
each credential on the authenticator, the derivation from `hmac-secret` output
to age keys, and the recipient, stanza and identity encodings.

This part is the contract between versions of the plugin, and between the plugin
and anything that reimplements it. [Versioning and the format
freeze](versioning.md) says when it may change.

- [Credentials](credentials.md) — what the plugin stores on the authenticator.
- [Key derivation](key-derivation.md) — from `hmac-secret` output to age keys.
- [Recipients](recipients.md) — the public `age1fido2-rk1…` encoding.
- [Stanzas](stanzas.md) — what an encrypted file's header carries.
- [Identities](identities.md) — the non-secret strings age hands the plugin.
- [Symmetric credentials](symmetric.md) — the opt-in per-file-secret mode.
- [Versioning and the format freeze](versioning.md)

The exact constants are collected in [Constants](../reference/constants.md), and
every encoding here has language-agnostic test vectors in the conformance
suite's `testdata/vectors/` (see [Testing](../engineering/testing.md)).
