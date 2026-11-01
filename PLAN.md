<!-- SPDX-License-Identifier: CC0-1.0
  -- SPDX-FileContributor: Jaxxen & NixIPI Spec contributors
  -->

# PLAN

This repository's own work and status. Project management, expected to go
stale; the books are the specifications.

## The move

1. [x] Acta's book into `books/acta/`, its corpus renamed by conversation.
2. [x] Nihil's book into `books/nihil/`: its corpus and data layer migrated to
       KDL, its corpus merged with the copies Acta's book imported.
3. [x] age-plugin-fido2-rk's book into `books/age-plugin-fido2-rk/`, its corpus
       merged with the session it shares with Acta.
4. [x] Acta drops its `toml` dependency and `acta migrate`, and its theme
       sources' notices take `&`.
5. [ ] The first commit, holding all three books (the user).
6. [ ] `nixipi/nixipi-spec` on GitLab; no pipeline until the NixIPI group
       runner exists.
7. [ ] Acta's repository, then Nihil's, drop their books and take the NixIPI
       spec as an input.
8. [ ] `age-plugin-fido2-rk-spec` removed, and `age-plugin-fido2-rk` recreated
       as the implementation.

## Later

- Each book's conformance checks, exported for an implementation's CI, and the
  covering check of each requirement in `requirements.json`.
- The naming and conformance policy: an implementation uses a program's name, or
  claims conformance, only when it passes that book's Nix check at the revision
  it pins.
- A core shared between books, cited across them.
- Named subsets of a book's requirements, such as a minimal Nihil.
- The NixIPI group runner, and the pipeline rules restored.
- The GitHub mirrors, none of which exist yet: `github.com/nixipi/nixipi-spec`
  and `github.com/nixipi/acta`, then Nihil's and the plugin's once they are
  hosted. README.md and AGENTS.md name a mirror once it exists.

## age-plugin-fido2-rk

**Provenance.** The book's requirements were drafted from the plan the author
approved, and most still wait in `provenance pending`. Each is put to the author
as a statement to confirm, word for word in an option, in rounds, and recorded
with `acta derive`; anything not confirmed leaves the book or becomes an open
question. The rounds paused on a KEM redesign the author raised (`mlkem1024p384`
by default, through Go's `crypto/hpke`) and on research held outside the
repository; they resume when the author is ready.

**Spikes** (the book's spikes page), first the ones most able to reshape the
design:

1. The YubiKey 5 run (firmware 5.8.0) answered silent-hmac, multi-hmac,
   two-salt and no-uv-generate, and partly attestation-object. Its results are
   not yet written into the book.
2. hmac-mc, ctaphid-cancel and bio-token need the implementation's own CTAP
   client or a YubiKey Bio. Reading a fresh key's getInfo, untouched, is the
   basis for a "set your key up first" message.
3. ctap-conformance, with the implementation's first CTAP client code.
4. runtime-secret, memfd-secret, landlock and mlockall, on the host.
5. sops-pin, encrypt-prompts and passless, with clients and the virtual key.

**Conformance suite**, in `conformance/age-plugin-fido2-rk/`:

1. The vector generator and `testdata/vectors/`.
2. The mock authenticator behind the test seam.
3. The contract suite, against the mock first, then real hardware.
4. The harness: vectors through the mock, transcripts, end to end with age, rage
   and sops, cancellation, the canary run.
5. Golden transcripts in `testdata/transcripts/`.
6. The virtual-key VM test.
7. Flake outputs for all of the above, and each requirement's covering check in
   `requirements.json`.
