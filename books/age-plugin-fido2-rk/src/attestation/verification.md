<!-- SPDX-License-Identifier: CC0-1.0
  -- SPDX-FileContributor: Jaxxen & age-plugin-fido2-rk contributors
  -->

# Verification

## The check

{{#quote Q-4f10d7}}

<!-- provenance pending -->

**RK-attest-eb9e1c** — An attestation verifies when all of these hold:

1. its format is `packed` with an `x5c` certificate chain;
2. its signature verifies over the authenticator data concatenated with the
   clientDataHash that `generate` sent, under the leaf certificate's public key
   (so an attestation replayed from another creation fails here);
3. the chain verifies, with Go's `crypto/x509`, from the leaf through the
   intermediates in `x5c` and the embedded ones up to one of the embedded trust
   anchors (or one added with `--attestation-roots`);
4. the leaf certificate's `id-fido-gen-ce-aaguid` extension, when present,
   equals the AAGUID in the authenticator data;
5. the leaf certificate meets the packed-attestation requirements: version 3,
   subject OU `Authenticator Attestation`, basic constraints CA false;
6. the authenticator data's RP ID hash is `SHA-256("age-plugin-fido2-rk")`;
7. the authenticator data's flags have user presence and attested credential
   data set, and user verification set for a UV credential.

**RK-attest-e39ac7** — `none` and self attestation never verify.

All of it is Go standard library: ECDSA and Ed25519 verification and X.509 chain
building. Nothing is fetched from the network.

## Binding the secret

Verifying that *a* credential is genuine is not enough; the recipient must come
from *that* credential.

{{#option O-306f5c}}

{{#option O-9689f2}}

<!-- provenance pending -->

**RK-attest-7f8837** — When `generate` used `hmac-secret-mc`, the plugin takes
the hmac output from the extension output inside the attested authenticator
data, which the attestation signature covers.

**RK-attest-8298d8** — When `generate` used a follow-up assertion, the plugin
verifies that assertion's signature under the credential public key from the
attested authenticator data before using its hmac output.

Either way the recipient is tied to the attested credential's authenticator
data. The output inside it travels encrypted under the PIN/UV channel, which
nothing authenticates, so [Detecting a
relay](../authenticator/generate.md#detecting-a-relay) completes the binding
against a relay that re-keys that channel.

**RK-attest-e57a20** — A [symmetric credential](../format/symmetric.md) derives
nothing at `generate`. Its recipient carries the attested credential public key,
and the binding is checked at every encryption instead (see [Binding at
encryption](../format/symmetric.md#binding-at-encryption)).

Spike [`attestation-object`](../reference/spikes.md#attestation-object) found
the dev key's attestation `packed`, with UP, UV and AT set, and its
`hmac-secret-mc` output inside the signed authenticator data.

## Trust anchors

{{#option O-b8798f}}

{{#option O-654b48}}

<!-- provenance pending -->

**RK-attest-c58e8f** — The plugin embeds Yubico's three FIDO attestation roots:
the original root (serial 457200631), the FIDO root of 2024 (serial 450203556),
and Attestation Root 1, which Yubico introduced for firmware 5.7.4 and later. It
also embeds the intermediates that Yubico keys do
not send in `x5c`, starting with "Yubico FIDO Attestation B2 1", and uses them
only to build a chain, never as trust anchors. Each certificate is embedded as
PEM, with its source URL and SHA-256 fingerprint recorded beside it, and each is
checked against Yubico's published values when it is added.

Yubico's 2024 FIDO root anchors genuine, FIDO-certified YubiKey Bio Series keys
and every Enterprise Profile model; without it, `generate` would refuse them as
counterfeit.

The dev key (firmware 5.8.0) chains to the newer root. Spike
[`attestation-object`](../reference/spikes.md#attestation-object) found its
`x5c` holding the leaf alone, issued by "Yubico FIDO Attestation B2 1", so
without the embedded intermediate no chain could be built. The older root has a
path-length constraint of zero that has tripped strict Go verifiers in the past;
the tests cover it with a real chain.

**RK-attest-81ea20** — `generate --attestation-roots FILE` adds the PEM roots in
`FILE` to the trust anchors for that run. That is how keys from other vendors
verify.

{{#option O-eb5e99}}

**RK-attest-97f2d7** — The plugin keeps no map from AAGUID to vendor or model,
and no AAGUID appears in its repository.

A model name would come from FIDO's Metadata Service, whose usage terms restrict
copying and distributing its metadata, so the plugin ships none. The
verification line names the vendor of the root its chain reached instead (see
[Policy](policy.md#output)), and error hints choose their tool by the key's HID
product name (see [Messages and errors](../interface/messages.md)).

An AAGUID allow-list was considered and rejected: the certificate chain is the
real check, and an allow-list goes stale with every new model, refusing genuine
hardware.

## What is not checked

<!-- provenance pending -->

**RK-attest-6d1b5c** — The plugin does not consult the FIDO Metadata Service
(MDS3).

MDS3 carries status reports, such as the EUCLEAK advisory for YubiKeys below
firmware 5.7. Using it needs network access, freshness checks and a cache, all
of which conflict with the plugin's [no-persistence](../host/no-persistence.md)
and no-network rules. It is [deferred](../roadmap/deferred.md).
