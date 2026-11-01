<!-- SPDX-License-Identifier: CC0-1.0
  -- SPDX-FileContributor: Jaxxen & age-plugin-fido2-rk contributors
  -->

# Summary

[age-plugin-fido2-rk](index.md)

# I — Foundations

- [Foundations](foundations/index.md)
  - [Goals and non-goals](foundations/goals.md)
  - [Threat model](foundations/threat-model.md)
  - [Terminology](foundations/terminology.md)

# II — Format

- [Format](format/index.md)
  - [Credentials](format/credentials.md)
  - [Key derivation](format/key-derivation.md)
  - [Recipients](format/recipients.md)
  - [Stanzas](format/stanzas.md)
  - [Identities](format/identities.md)
  - [Symmetric credentials](format/symmetric.md)
  - [Versioning and the format freeze](format/versioning.md)

# III — Authenticator

- [Authenticator](authenticator/index.md)
  - [The CTAP2 client](authenticator/ctap-client.md)
  - [Device selection](authenticator/device-selection.md)
  - [User verification](authenticator/user-verification.md)
  - [Generating a credential](authenticator/generate.md)
  - [Decrypting](authenticator/decrypt.md)
  - [Encrypting to a symmetric credential](authenticator/encrypt.md)
  - [Credential management](authenticator/credential-management.md)
  - [Cancellation and robustness](authenticator/cancellation.md)

# IV — Attestation

- [Attestation](attestation/index.md)
  - [Verification](attestation/verification.md)
  - [Policy](attestation/policy.md)
  - [Anchoring rederived recipients](attestation/anchoring.md)

# V — Host security

- [Host security](host/index.md)
  - [No persistence](host/no-persistence.md)
  - [Memory](host/memory.md)
  - [Process hardening](host/process-hardening.md)
  - [Beyond the plugin](host/beyond-the-plugin.md)

# VI — Platforms

- [Platforms](platforms/index.md)
  - [Platform sets](platforms/platform-sets.md)
  - [Linux](platforms/linux.md)
  - [Windows](platforms/windows.md)
  - [macOS](platforms/macos.md)

# VII — Interface

- [Interface](interface/index.md)
  - [Commands](interface/commands.md)
  - [Plugin mode](interface/plugin-mode.md)
  - [Messages and errors](interface/messages.md)
  - [Environment](interface/environment.md)
  - [Transcripts](interface/transcripts.md)

# VIII — Integrations

- [Integrations](integrations/index.md)
  - [age and rage](integrations/age-rage.md)
  - [sops](integrations/sops.md)
  - [sops-nix](integrations/sops-nix.md)
  - [Installation](integrations/installation.md)

# IX — Engineering

- [Engineering](engineering/index.md)
  - [Repositories](engineering/repositories.md)
  - [Repository layout](engineering/layout.md)
  - [Conformance](engineering/conformance.md)
  - [Testing](engineering/testing.md)
  - [Continuous integration](engineering/ci.md)
  - [Dependencies](engineering/dependencies.md)
  - [Releases and hosting](engineering/releases.md)

# X — Guides

- [Guides](guides/index.md)
  - [Getting started](guides/getting-started.md)
  - [Backup, rotation and loss](guides/lifecycle.md)
  - [Hardening your system](guides/hardening.md)

# XI — Reference

- [Reference](reference/index.md)
  - [Requirement index](reference/requirements.md)
  - [Commitment index](reference/commitments.md)
  - [Quote index](reference/quotes.md)
  - [Option index](reference/options.md)
  - [Derived index](reference/derived.md)
  - [Retired identifiers](reference/retired.md)
  - [Constants](reference/constants.md)
  - [Verification spikes](reference/spikes.md)
  - [Open questions](reference/open-questions.md)

# XII — Roadmap

- [Roadmap](roadmap/index.md)
  - [Deferred](roadmap/deferred.md)
  - [Accepted costs](roadmap/accepted-costs.md)

# XIII — Method

- [Method](method/index.md)
  - [Identifiers](method/identifiers.md)
  - [Changing the book](method/changes.md)
  - [Security disclosure](method/security.md)
  - [SECURITY.md](method/security-policy.md)
