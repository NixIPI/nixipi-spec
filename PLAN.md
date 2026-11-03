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
5. [x] The first commit, holding all three books (the user).
6. [x] `nixipi/nixipi-spec` on GitLab; no pipeline until the NixIPI group
       runner exists.
7. [x] Acta's repository, then Nihil's, drop their books and take the NixIPI
       spec as an input.
8. [x] `age-plugin-fido2-rk-spec` removed, and `age-plugin-fido2-rk` recreated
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
- The shared NixIPI infrastructure flake: once it exists, each repository takes
  its pipeline, Renovate configuration and release job from it.
- The shared security policy on jaxxen.dev: once it is published, each book's
  `SECURITY.md` and disclosure chapter point to it.
- The GitHub mirrors, none of which exist yet: `github.com/nixipi/nixipi-spec`,
  `github.com/nixipi/acta` and `github.com/nixipi/nihil`, then the plugin's
  once it is hosted. README.md and AGENTS.md name a mirror once it exists.
- acta-mcp, the next iteration of Acta, and with it linked prose: every block
  of AI-written prose links to a statement Acta provides, paragraph by
  paragraph, even where it states no requirement, and no AI-written prose is
  exempt. As with unconfirmed derived statements, a book can choose to fail CI
  on unlinked prose. Decided in the conversation whose corpus is
  `corpus/2026-10-23-dd2adbc3.kdl`, and quoted when acta-mcp's book is written.
- Where the site is published. Before the move, Nihil's pipeline deployed its
  book to Cloudflare Pages with `wrangler pages deploy`, taking
  `CF_PAGES_PROJECT`, `CLOUDFLARE_API_TOKEN` and `CLOUDFLARE_ACCOUNT_ID` as
  GitLab CI variables, with the Cloudflare configuration to be managed as code
  in the private `nixipi/dotdev` repository. Nihil's book is to be deployed at
  `nihil.nixipi.dev`, which is not set up yet.

## Nihil

| Part | Status |
|---|---|
| I — Foundations | written; `N-model-f694bd` replaced by `N-model-f26149` |
| II — Configuration | written |
| III — Policy | not started |
| IV — Isolation | not started |
| V — Provision | not started |
| VI — Session services | not started |
| VII — Compositor | not started |
| VIII — Shell | not started |
| IX — Renderer | not started |
| X — Lifecycle | not started |
| XI — Control and diagnostics | not started |
| XII — Reference | the three indexes generate; the rest not started |
| XIII — Guides | not started |
| XIV — Non-goals and roadmap | accepted costs written; post-v1 holds two entries |
| XV — Changelog | not started |
| XVI — Method | provenance, identifiers, retirement and security disclosure written |

**Next: Part III — Policy.** The compiler chapter hands Part III the lock file:
what it records for each subject and how Nihil reads it. Tiers, `zero`,
closures, reload, handlers and workspace constraints are decided in Nihil's root
conversation and need quoting rather than asking, but read the chapters Part II
wrote first, because tiers are merged by the compiler's modules rather than by
the NixOS module alone.

**Owed by parts not yet written:**

- **Part III — Policy:** the compiled output carries the list of host
  conditions the build left unsettled. What carries it, most likely the lock,
  is the lock file chapter's to say.
- **Part X — Lifecycle:** where the refusal of a session is shown. The user has
  authenticated and the session will not start, so the condition has to be
  named somewhere they can read it. Not yet asked.

**Stated since, waiting for their parts.** Each was said in the conversation
whose corpus is `corpus/2026-10-23-dd2adbc3.kdl`, and is quoted when the part
that needs it is written:

- **Defense in depth (Parts IV, V and VIII).** Every file encrypted at rest with
  age, readable only by authorized subjects and declared age admins. A subject
  could be provisioned an age key only it can read, or each new-subject
  operation could require user verification with a FIDO2 credential. The file
  manager and file portals would require user verification to read, and rage's
  file mounting may help. This ties Nihil to age-plugin-fido2-rk.
- **The GPU off NixOS (Parts V and IX).** Graphical programs built from nixpkgs
  look for drivers at `/run/opengl-driver`, which only NixOS provides. Nihil has
  to resolve that to be usable off NixOS, for its subjects and for itself, and
  it is likely a row in `prerequisites.kdl`.
- **A minimal Nihil.** A smaller Nihil compiled from a subset of the
  requirements rather than a fork; see the named subsets under Later.
- **The code as state (Method).** The book is the source and the code is
  compiled from it, so the code can be recompiled from the book alone as
  implementers change. The Method chapter takes this reasoning now that the
  book is here.

## age-plugin-fido2-rk

**Provenance.** The book's requirements were drafted from the plan the author
approved, and most still wait in `provenance pending`. Each is put to the author
as a statement to confirm, word for word in an option, in rounds, and recorded
with `acta derive`; anything not confirmed leaves the book or becomes an open
question. The rounds paused on a KEM redesign the author raised (`mlkem1024p384`
by default, through Go's `crypto/hpke`) and on research held outside the
repository; they resume when the author is ready.

**Spikes** (the book's spikes page). Run and written into the book:
silent-hmac, multi-hmac, two-salt, no-uv-generate, attestation-object, hmac-mc,
ctaphid-cancel, fresh-key, bio-token, runtime-secret, memfd-secret, landlock,
sops-pin, encrypt-prompts, windows-no-uv, windows-raw-salt, windows-picker and
canokey, ctap-conformance and mlockall, the last two with the implementation's
own code. passless is superseded by canokey. The final build passed on hardware
on 2026-11-03: touch selection among three keys, the two-key loop, sops, every
fresh-token path, and a YubiKey Bio's consolidated prompts.

**Open questions** (the book's open-questions page) are ruled on, and each
ruling is written into its chapter.

**Conformance suite**, in `conformance/age-plugin-fido2-rk/`:

1. [x] The vector generator and `testdata/vectors/`.
2. [x] The mock authenticator behind the test seam, moved from the
   implementation's test helper.
3. [ ] The contract suite, against the mock first, then the virtual key and
   real hardware. It needs a CTAP client of the suite's own.
4. [ ] The harness. Done: vectors through `recipients`, `pinned-identities` and
   the plugin protocol, end to end with age and rage, the refusals, the canary
   run, `-o`, cancellation and signals, `ptrace`. Still to come: sops, the
   golden transcripts, and the full loop of Getting started against two keys.
5. [ ] Golden transcripts in `testdata/transcripts/`.
6. [ ] The virtual-key VM test with QEMU's CanoKey.
7. [ ] Flake outputs. Done: the mock, the harness, the vector check and
   `lib.age-plugin-fido2-rk.conformance`. Still to come: the VM test, and each
   requirement's covering check in `requirements.json`.

**The first release**, `age-plugin-fido2-rk-v1.0`, freezes the format once the
provenance rounds, the spikes and the conformance suite are done.
