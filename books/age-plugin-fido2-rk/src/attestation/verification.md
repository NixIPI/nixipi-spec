<!-- SPDX-License-Identifier: CC0-1.0
  -- SPDX-FileContributor: Jaxxen & age-plugin-fido2-rk contributors
  -->

# Verification

## The check

{{#quote Q-4f10d7}}

<!-- provenance pending -->

**RK-attest-f3f507** — An attestation verifies when all of these hold:

1. its format is `packed` with an `x5c` certificate chain;
2. its signature verifies over the authenticator data concatenated with the
   clientDataHash that `generate` sent, under the leaf certificate's public key
   (so an attestation replayed from another creation fails here);
3. the chain verifies, with Go's `crypto/x509`, up to one of the embedded trust
   anchors (or one added with `--attestation-roots`);
4. the leaf certificate's `id-fido-gen-ce-aaguid` extension, when present,
   equals the AAGUID in the authenticator data;
5. the leaf certificate meets the packed-attestation requirements: version 3,
   subject OU `Authenticator Attestation`, basic constraints CA false;
6. the authenticator data's RP ID hash is `SHA-256("age-plugin-fido2-rk")`.

**RK-attest-e39ac7** — `none` and self attestation never verify.

All of it is Go standard library: ECDSA and Ed25519 verification and X.509 chain
building. Nothing is fetched from the network.

## Binding the secret

Verifying that *a* credential is genuine is not enough; the recipient must come
from *that* credential.

{{#option O-306f5c}}

<!-- provenance pending -->

**RK-attest-7f8837** — When `generate` used `hmac-secret-mc`, the plugin takes
the hmac output from the extension output inside the attested authenticator
data, which the attestation signature covers.

**RK-attest-8298d8** — When `generate` used a follow-up assertion, the plugin
verifies that assertion's signature under the credential public key from the
attested authenticator data before using its hmac output.

Either way the recipient is cryptographically tied to the attested credential.

**RK-attest-e57a20** — A [symmetric credential](../format/symmetric.md) derives
nothing at `generate`. Its recipient carries the attested credential public key,
and the binding is checked at every encryption instead (see [Binding at
encryption](../format/symmetric.md#binding-at-encryption)).

Pending spike [`attestation-object`](../reference/spikes.md#attestation-object):
captures the dev key's attestation object to confirm the packed format, the
chain shape under Yubico's current root, and that the `hmac-secret-mc` output
sits inside the signed authenticator data.

## Trust anchors

<!-- provenance pending -->

**RK-attest-24c14c** — The plugin embeds Yubico's FIDO attestation roots: the
original root (serial 457200631) and the root Yubico introduced in 2025 for
firmware 5.7.4 and later. Each is embedded as PEM, with its source URL and
SHA-256 fingerprint recorded beside it, and each is checked against Yubico's
published values when it is added.

The dev key (firmware 5.8.0) chains to the newer root. The older root has a
path-length constraint of zero that has tripped strict Go verifiers in the past;
the tests cover it with a real chain.

**RK-attest-81ea20** — `generate --attestation-roots FILE` adds the PEM roots in
`FILE` to the trust anchors for that run. That is how keys from other vendors
verify.

**RK-attest-693b24** — The plugin keeps a small map from AAGUID to vendor and
model name. It is used to print the model on the verification line (falling back
to the leaf certificate's subject) and to choose which vendor's tool error hints
name (see [Messages and errors](../interface/messages.md)). It is never
consulted for a security decision.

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
