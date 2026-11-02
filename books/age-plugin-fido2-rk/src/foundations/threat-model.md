<!-- SPDX-License-Identifier: CC0-1.0
  -- SPDX-FileContributor: Jaxxen & age-plugin-fido2-rk contributors
  -->

# Threat model

What a conformant plugin defends against, what it does not, and why. A claim
anywhere in this book that exceeds this chapter is a mistake in that chapter,
not a stronger guarantee.

## The one fact everything rests on

A FIDO2 login is a signature over a fresh challenge: worthless once used. This
plugin is different. It asks the key for its `hmac-secret` output **with a fixed
salt**, so the output is the same 32 bytes every time, and the age private key
is derived from it.

<!-- provenance pending -->

**RK-model-f93758** — The `hmac-secret` output of a credential is treated as
that credential's long-term private key material. Every requirement on how the
plugin handles it follows from that classification.

That is the price of encrypting without the key: a recipient is a public key, so
a matching private key must exist somewhere. The authenticator regenerates it on
demand rather than storing it on the host, and it is present in the host's
memory during every decryption. Whoever captures it once can decrypt every file
ever encrypted to that recipient, offline, forever. -hmac has the same property.

## In scope

{{#quote Q-4f10d7}}

<!-- provenance pending -->

**RK-model-ad6302** — The plugin protects encrypted files against an attacker
who holds the files but not the security key, including one who also holds the
host's disk.

**RK-model-8cbac8** — The plugin protects against harvest-now-decrypt-later
attacks by a future quantum computer, for files encrypted to post-quantum
recipients.

The `hmac-secret` derivation is symmetric (HMAC-SHA256) and is not the weak
link; the asymmetric wrap is, and the hybrid KEM covers it.

**RK-model-0b40d7** — The plugin protects against a rogue device impersonating a
FIDO2 authenticator at credential creation, by verifying hardware attestation
before a recipient is ever printed.

A fake "key" (BadUSB, malicious firmware) could otherwise hand back a secret its
maker knows, and everything encrypted to the resulting recipient would be
theirs. [Attestation](../attestation/index.md) specifies the check.

**RK-model-827145** — The plugin leaves no secret on the host after it exits:
not on disk, not in a core dump, not in swap where the kernel offers a way to
prevent it. [Host security](../host/index.md) specifies the measures.

## Out of scope

{{#option O-9689f2}}

{{#option O-9676ec}}

{{#option O-6f813b}}

{{#quote Q-87043c}}

<!-- provenance pending -->

**RK-model-13fe79** — Malware running as the user on an unlocked host while the
key is plugged in is out of scope. It can request this relying party's assertion
when the user touches the key for something else ("touch confusion"), and it can
record the PIN as it is typed.

A fingerprint key changes nothing here: the scan proves the user is present, not
which request they meant to approve. User verification raises the cost of using
a *stolen* key; it does not defend an already-compromised session.

**RK-model-1fcbcd** — A host compromised during a decryption is out of scope.
For a default credential it can capture the derived private key, which decrypts
every file encrypted to that credential's recipient. For a [symmetric
credential](../format/symmetric.md) it can capture only the wrapping keys of the
files decrypted or encrypted while it was compromised.

This is why [platform sets](../platforms/platform-sets.md) exist: a credential
that is ever used on a weaker host should be a separate credential, on a
separate key, so that a compromise there exposes only what was encrypted to it.
The key matters as much as the credential: a compromised host given one PIN and
touch for this RP obtains the secret of every PIN-protected credential on the key
in front of it, whatever its platform set. On Windows the plugin's own prompts
look the same as such a request, so Windows credentials need keys of their own,
which is why Windows is deferred until after v1 (see
[Windows](../platforms/windows.md#why-it-needs-separate-keys)).
Making that credential symmetric narrows the exposure further, to the files
actually handled there.

**RK-model-36ec13** — Loss of the security key, or a FIDO reset, destroys its
credentials and therefore every file encrypted only to them. The plugin
mitigates this by guidance, not by mechanism: it pushes the user to enroll a
second key or an offline recipient, and encrypt to both.

**RK-model-91bc96** — A device between the host and the authenticator that takes
part in the PIN/UV protocol on both sides — a malicious hub, cable or proxy
relaying a genuine key — is out of scope, as a compromised host is. It learns
the PIN and every `hmac-secret` output that crosses it.

The PIN/UV protocol's key agreement is not authenticated, so neither side can
tell such a relay from the authenticator. A signature, from the attestation key
or the credential, covers the authenticator data in which an output travels
encrypted, not the decryption the host performs, so it cannot tell either. The
plugin does catch a relay that re-keys the channel, at
[`generate`](../authenticator/generate.md#detecting-a-relay) and when
[encrypting to a symmetric credential](../format/symmetric.md#binding-at-encryption):
asked for the same salt twice, such a relay cannot hand back two equal outputs
without altering the signed data.

**RK-model-ae131f** — The post-quantum claim covers files and recipients, not
the channel between host and authenticator. CTAP's PIN/UV protocol protects the
salts, the outputs and the PIN on the wire with a P-256 key agreement, so
someone who records that USB traffic and later has a quantum computer can
recover them. That is out of scope.

Exploiting it needs a capture of the USB traffic itself, made at the time.

Spike [`silent-hmac`](../reference/spikes.md#silent-hmac) found that the dev
YubiKey 5 (firmware 5.8.0) refuses `hmac-secret` without a touch: an assertion
with `up = false` that asks for it fails with `CTAP2_ERR_UP_REQUIRED`, by
credential ID and by discovery, with and without UV, while one without
`hmac-secret` succeeds. On that key no local process can evaluate a
credential's secret without the user's touch. Other authenticators may differ,
and the plugin itself always requests user presence.

## Trust in the authenticator

<!-- provenance pending -->

**RK-model-091625** — The authenticator is trusted to keep credential secrets
inside it and to enforce user presence and user verification as CTAP specifies.
A genuine authenticator that fails at this is out of scope.

Attestation keys are batch keys shared by many devices, and EUCLEAK showed lab
extraction of key material from Infineon-based YubiKeys below firmware 5.7.
Attestation verification is as strong as the weakest device in the batch.
