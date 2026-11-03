<!-- SPDX-License-Identifier: CC0-1.0
  -- SPDX-FileContributor: Jaxxen & age-plugin-fido2-rk contributors
  -->

# Policy

## On by default, never a silent downgrade

{{#quote Q-16ed74}}

{{#option O-a90596}}

<!-- provenance pending -->

**RK-attest-ee43f1** — `generate` attests every credential unless the user
passes `--no-attestation`. There is no other way to skip it.

**RK-attest-646940** — Without `--no-attestation`, every outcome other than a
verified attestation is a refusal, never a warning. Each refusal ends with a
`hint:` naming `--no-attestation` and how to fix the cause.

**RK-attest-fd48f1** — When verification fails after the credential was created
— a bad signature or chain, an AAGUID mismatch, `none` or self attestation —
`generate` deletes the new credential with credential management immediately,
then refuses. The failure is reported as a possible rogue device.

No recipient was ever printed for that credential, so nothing can have been
encrypted to it, and leaving it would only leave a suspect entry in a slot. A
detected relay is the only other reason the plugin deletes a credential without
being asked (see [Credential
management](../authenticator/credential-management.md#deleting)).

**RK-attest-8a155d** — A credential created with attestation has `user.id` flag
bit 1 set, and so does its recipient. A credential created with
`--no-attestation` has it clear.

Because failure deletes the credential, a surviving credential with bit 1 set is
one whose attestation verified.

## Replay

<!-- provenance pending -->

**RK-attest-9b1c43** — The clientDataHash sent with
`authenticatorMakeCredential` is `SHA-256("age-plugin-fido2-rk/v1/attest" ‖
user.id)`.

`user.id` contains 14 fresh random bytes, so every creation's challenge is
unique, and an attestation recorded from an earlier creation cannot verify.

## Output

On success:

```
attestation: Yubico (fw 5.8.0) ✓
```

{{#option O-7be13b}}

<!-- provenance pending -->

**RK-attest-1b1af3** — The verification line names the vendor of the embedded
root its chain reached, `Yubico`, or, for a root from `--attestation-roots`, the
leaf certificate's subject organization, or its common name when it has none;
and the firmware version from `authenticatorGetInfo`.

## Tests

{{#option O-7de6e7}}

<!-- provenance pending -->

{{#option O-eb5e99}}

**RK-attest-d038da** — The attestation tests use generated certificate chains
and tampered variants of each (signature, chain, AAGUID, leaf profile); a
self-attesting mock; and an end-to-end check that every refusal leaves no
credential behind. No object captured from a real key enters a repository: its
authenticator data and certificate carry the key's AAGUID.
