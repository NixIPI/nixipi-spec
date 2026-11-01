<!-- SPDX-License-Identifier: CC0-1.0
  -- SPDX-FileContributor: Jaxxen & age-plugin-fido2-rk contributors
  -->

# Open questions

Decisions this book makes that the author has not yet ruled on. Each was made
deliberately, with the reasoning given, and stands until it is ruled on. When
one is ruled on, its entry is deleted and the chapter is updated if the ruling
differs.

## Symmetric credentials

The author decided that [symmetric credentials](../format/symmetric.md) ship in
v1 as an opt-in. The details below are the book's.

1. **Flag bit 5 and the `Sym` token.** A symmetric credential sets flag bit 5
   (`0x20`), cannot also be classic, and shows `Sym` where the display name
   shows the KEM.
2. **The recipient names the credential.** Encryption must ask one specific
   credential, so the symmetric recipient carries an algorithm byte, a
   credential-ID length byte, the credential ID, and the compressed credential
   public key (around 170 characters in all). The public key is there to verify
   each encryption's assertion.
3. **Signature check at every encryption.** Attestation at `generate` cannot
   protect a secret that is produced again at each encryption, so the plugin
   verifies each encryption's assertion signature against the attested public
   key in the recipient, and refuses a recipient whose flags differ from the
   credential's `user.id`.
4. **The stanza marks itself: `-> fido2-rk 1 <uv> sym <salt>`.** The default
   stanza keeps its approved shape; a `sym` argument distinguishes the symmetric
   kind. The alternative is an explicit kind argument in both forms (`pk` and
   `sym`), which would change the default stanza's approved shape.
5. **Sealing: HKDF to a single-use key, then ChaCha20-Poly1305 with a zero
   nonce,** as age's scrypt stanza does. The body is 32 bytes.
6. **Labeled `postquantum`.** Nothing asymmetric protects a symmetric file, so
   it may share a file with post-quantum recipients and not with classic ones.
7. **Two salts per assertion when decrypting,** using `hmac-secret`'s optional
   second salt, so a file mixing one default and one symmetric stanza still
   costs one touch.
8. **`--symmetric --no-uv` is allowed**: per-file secrets that need only a
   touch. Generating any symmetric credential takes one touch, because nothing
   is derived at `generate`.

## Repositories and conformance

The author decided to split the specification from the implementation, keep the
implementation under the plugin's name, move conformance into the
specification, use a CTAPHID-over-socket test seam, and record the shared
infrastructure intent. The details below are the book's.

9. **The language of the spec tooling.** The vector generator, the mock
   authenticator and the harness must share no code with any implementation.
   Recommended: Python, with python-fido2 for the contract suite's CTAP client
   and the pinned `age` binary for ML-KEM. A different language from the Go
   implementation makes independence natural. Go would also work, as long as it
   imports nothing from an implementation.
10. **The seam's mechanics.** `AGE_FIDO2_RK_MOCK` holds a colon-separated list
    of socket paths; sockets are `SOCK_SEQPACKET`, one 64-byte report per
    packet; a mock device's display name is `mock authenticator (<path>)`.
11. **Specification release tags.** `age-plugin-fido2-rk-vMAJOR.MINOR`, where
    minor means no conformant implementation's behavior changes, and the format
    freezes at `age-plugin-fido2-rk-v1.0`. The author has ruled on the tag's
    name; the meaning of minor and the freeze are the book's.
12. **Which tests moved.** Black-box checks (vectors through the mock,
    transcripts, end-to-end, cancellation through the mock's recorded traffic,
    the canary run, `ptrace` refusal, `-o` behavior) moved to the conformance
    suite. Checks only reachable from inside (Landlock, `PR_GET_DUMPABLE`,
    secret-buffer zeroing, `memfd_secret`, the Windows refusal rules, fuzzing)
    stay the implementation's own.
13. **`SECURITY.md` in the implementation repository** is a short pointer to the
    specification's `SECURITY.md` with the key fingerprint, rather than a second
    full copy that could drift.
