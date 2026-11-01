<!-- SPDX-License-Identifier: CC0-1.0
  -- SPDX-FileContributor: Jaxxen & age-plugin-fido2-rk contributors
  -->

# Stanzas

A stanza is what one recipient contributes to an age file header. It is written
by the encryptor, read by every decryptor that holds the file, and outlives
every key involved, so it says as little as possible.

## Encoding

{{#option O-d36931}}

<!-- provenance pending -->

**RK-format-774d61** — Wrapping a file key for a recipient produces one stanza:

```
-> fido2-rk 1 <uv> <inner args…>
<inner body>
```

where:

- `1` is the stanza format version;
- `<uv>` is `uv` for a UV credential and `up` for a `--no-uv` credential;
- `<inner args…>` and `<inner body>` are the arguments and body of the native
  stanza that age produces when it wraps the same file key to the credential's
  native recipient (`X25519` or `mlkem768x25519`).

**RK-format-88a651** — The UV bit is the only metadata a default stanza carries.
The KEM, the platform set and the attestation bit are never written into a file.

The decryptor needs the UV bit to know which kind of assertion to make before it
can learn anything else (see [Decrypting](../authenticator/decrypt.md)).
Everything else comes from the credential the authenticator returns. A stanza
names no credential, so files cannot be linked to the credential they were
encrypted to.

The cost of that unlinkability is that a decryptor cannot tell, before asking
the authenticator, whether a stanza is for one of its credentials.
[sops](../integrations/sops.md) spells out where that costs an extra prompt.

## Unwrapping

A [symmetric credential](symmetric.md) has a stanza form of its own, `->
fido2-rk 1 <uv> sym <salt>`, specified with it.

<!-- provenance pending -->

**RK-format-c2a94c** — To unwrap, the plugin rebuilds the inner stanza with type
`X25519` (classic credential) or `mlkem768x25519` (post-quantum credential),
taking the type from the returned credential's flags and the arguments from
`<inner args…>`, and passes it to the corresponding age identity.

**RK-format-90e32b** — A `fido2-rk` stanza whose version argument is not `1`, or
whose `<uv>` argument is neither `uv` nor `up`, is not claimed and does not
cause an authenticator request.

## Native stanzas

A file encrypted to a [native recipient](recipients.md#native-recipients)
carries a plain `X25519` or `mlkem768x25519` stanza, indistinguishable from one
written for any other age key.

{{#option O-4ffcb2}}

<!-- provenance pending -->

**RK-format-b867d7** — Native stanzas are claimed only by identities that opt in
to them (see [Identities](identities.md)), and they are always unwrapped with a
UV assertion.
