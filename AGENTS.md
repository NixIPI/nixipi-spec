<!-- SPDX-License-Identifier: CC0-1.0
  -- SPDX-FileContributor: Jaxxen & NixIPI Spec contributors
  -->

# AGENTS.md

Rules for any agent working in this repository, assuming no prior context. Read
this file completely before taking any action.

## What this repository is

The NixIPI spec holds the specifications NixIPI's programs are built from: one
book per program, the decision corpus every book quotes, and the
machine-readable conditions an implementation's CI gates on. NixIPI reads two
ways, both meant: Identity & Policy Infrastructure, and Identity, Policy, &
Infrastructure, with Nix.

Its name is NixIPI Spec, and prose calls it the NixIPI spec; the name is never
hyphenated. `nixipi-spec` is its slug, for paths, URLs and identifiers. Links
and code name the GitLab group and the GitHub organization in lowercase:
`gitlab.com/nixipi/nixipi-spec`, `gitlab:nixipi/acta`, `github.com/nixipi/acta`.

The book is the source. An implementation is compiled from it, and the
executable from the implementation. Implementations live in their own
repositories and pin a revision of this one.

| Book | Prefixes | Implementation |
|---|---|---|
| `books/acta/` | `A-`, `CM-` | `nixipi/acta` |
| `books/nihil/` | `N-`, `C-` | `nixipi/nihil` |
| `books/age-plugin-fido2-rk/` | `RK-`, `C-` | `nixipi/age-plugin-fido2-rk` |

## Before you change anything

**A session that starts without context reads first and changes nothing.** Read
this file, `PLAN.md`, and the parts of the books the work touches. Then tell the
user what you understand and what the books do not answer, and wait for an
explicit OK. Until then, the working tree is not yours to edit.

## Layout

- `acta.kdl`: the books, the corpus and their settings.
- `books/<name>/`: one book, named as its program, holding its `book.toml`,
  `src/`, `data/`, `theme/`, `requirements.json` and `SECURITY.md`.
- `corpus/`: the decision corpus, shared by every book.
- `site/index.html`: the site's root page, linking every book; the site's
  build fails if a book is missing from it.
- `LICENSES/`, `flake.nix`, `ci.sh`, `.gitlab-ci.yml` and `scripts/` at the
  root.

## The documentation model

**Every book is specification-first.** An implementation must be derivable from
its book alone. A fact an implementer needs that the book does not hold is a
specification gap: it is raised with the user and written into the book, never
filled silently in an implementation.

`PLAN.md` carries this repository's own work and is expected to go stale.

### Hard rules

1. **Never invent a requirement.** Every normative statement derives from a
   decision the user made or accepted. Where none exists, ask for one.
2. **Every requirement and commitment carries provenance**: `{{#quote}}`,
   `{{#option}}`, `{{#derived}}` or `{{#data}}` earlier in its section, checked
   by `acta check`. A section still waiting is marked
   `<!-- provenance pending: … -->`; never leave one unmarked.
3. **Three classes, never confused.** A quotation (`Q-`) is only ever the
   user's own words. A selected option (`O-`) is an option the user chose,
   whose text the assistant wrote; it is never called a quote. A derived
   statement (`D-`) is a statement the user confirmed, recorded as the text
   they read, word for word. Material the user sent is not material they wrote:
   a pasted summary or a brief from another session never gets a `Q-`.
   Misattributing a selected option or a derived statement as the user's own
   words is the most serious error possible here.
4. **Quotes are corrected for mechanics and nothing else.** Typography and
   terminology are voice and are never normalized. The test is whether the user
   would recognize the sentence as their own.
5. **A record is never edited.** A part later shown false is cut with
   `acta cut`.
6. **The latest statement governs.** Write from the later decision.
7. **Identifiers.** Requirements are `<prefix>-<area>-<6 hex>` and commitments
   `<prefix>-<6 hex>`, with each book's prefixes and areas in `acta.kdl`. Write
   `??????` for a new hex and run `acta allocate`; never choose one by hand.
   Every identifier and corpus key in the repository draws from one pool, and a
   retired hex, listed in its book's retired list, is never reused.
8. **Never hand-write a table that exists in a book's `data/`.** Use
   `{{#data <name>}}`.
9. **Every page carries its book's footer**, set in `acta.kdl`:
   `Quotes authored by Jaxxen & <project>'s contributors · Prose written by AI ·
   CC0 1.0`. Do not remove or override it.
10. **Every book gives implementations machine-readable conditions.** Run
    `acta export` after changing requirements; `acta check` refuses a
    `requirements.json` that is missing or stale.

## The decision corpus

Quotes, selected options and derived statements live in `corpus/`, one KDL file
per conversation, shared by every book. A file is named for its conversation's
first day and the first eight characters of its session ID, such as
`2026-10-18-a0872984.kdl`, and its leading comment says what the conversation
was about.

Records are extracted with `acta find`, `acta add`, `acta derive` and
`acta cut`, never typed. **Ask the user where the archives are. Never record an
archive's path in the repository, and never read anything else outside it.**
Where the user's words name an archive's path, every quote cuts it. Run
`acta verify` whenever an archive is at hand; CI cannot.

## Commits

**Never commit, push, tag, or open a merge request without an explicit OK from
the user. Never infer permission from context, from a plan, or from a prior
OK.**

**Never run `git commit` at all; the user runs it.** Commits and tags are signed
with the user's own keys, so anything you create is unsigned. The same holds for
anything that creates or rewrites a signed object: `git commit --amend`,
`git tag -s`, `git rebase`, `git cherry-pick`, `git merge`.

Instead, propose the commit in full:

1. Run `./ci.sh` and confirm what is staged is exactly what you intend.
2. Give the message in one `txt` block: title, blank line, description, blank
   line, trailer.

```txt
scope[(sub[, sub]...)][, scope...][!]: imperative lowercase summary
```

A book's name is the scope for a change to it, with its parts as sub-scopes:
`acta(render)`. A book's conformance suite, in `conformance/<book>/`, is the
sub-scope `conformance`: `age-plugin-fido2-rk(conformance)`. The root documents
are `docs(agents, plan, readme, security)`,
and `corpus`, `flake`, `ci`, `scripts`, `git` and `all` cover the rest. A scope
appears at most once in each form. `!` before the colon marks a breaking change.

AI-assisted commits end with exactly one trailer:

```txt
Co-authored-by: Claude <noreply@anthropic.com>
```

## Licensing

Every file is CC0 1.0 and opens with its notice, in its language's multi-line
comment form, followed by one blank line:

```
/* SPDX-License-Identifier: CC0-1.0
 * SPDX-FileContributor: Jaxxen & <project> contributors
 */
```

`<project>` is the book a file belongs to, or `NixIPI Spec` for a file outside
every book. The notice carries no year. A shebang stays on line 1 with the block
after it. `LICENSES/`, `flake.lock` and generated JSON are exempt;
`scripts/lint-spdx.sh` checks the rest. Confirm with the user before adding or
changing any notice.

No AAGUID, and nothing that cannot be licensed, enters the repository: not in a
book, the corpus, a conformance suite or its vectors. That excludes data from
FIDO's Metadata Service and objects captured from a real key. A question that
will be recorded in the corpus names no AAGUID either. `checks.uuid` fails on
any UUID outside a corpus file named for its session, and on any 32-digit hex
string after the word `aaguid`.

## CI

`./ci.sh` runs the jobs `.gitlab-ci.yml` defines, locally. The jobs are for the
NixIPI group runner; until it exists, GitLab runs no pipeline.

## Hosting

`gitlab.com/nixipi/nixipi-spec` is canonical. Its read-only GitHub mirror,
`github.com/nixipi/nixipi-spec`, does not exist yet, and neither does any other
NixIPI mirror on GitHub. Every hosting step is outward-facing and is confirmed
with the user first.

## The books

### Acta

Acta is unstable: its formats, directives, configuration and commands change
without notice, and its book says so. A replaced requirement or commitment is
removed and listed in `books/acta/data/retired.kdl` while Acta is below 1.0.

### Nihil

Requirements are `N-<area>-<hex>`, with the areas its `areas` table lists, and
commitments `C-<hex>`. Method chapters carry no identifiers, except the
commitments in the disclosure chapter.

**Until Nihil first runs**, a replaced requirement or commitment is removed from
its chapter and listed in `books/nihil/data/retired.kdl`, and the Changelog part
stays empty. Supersession through the Changelog begins once Nihil runs.

Nihil's NixOS module reads the book's data layer through its JSON twins, so a
change to a table is a change to the module's input: run `acta export`.

### age-plugin-fido2-rk

Requirements are `RK-<area>-<hex>` and commitments `C-<hex>`. Its conformance
suite lives in `conformance/age-plugin-fido2-rk/`, and the book is released by
signed tags of the form `age-plugin-fido2-rk-vMAJOR.MINOR`.

- **What the book decides itself is an open question.** Where the book had to
  decide something the user has not ruled on, it lists it on its open-questions
  page with the reasoning, and it stands until it is ruled on.
- **Pending spikes are explicit.** A statement that depends on an unverified
  fact opens with "Pending spike" and links its entry in the book's spikes page.
  When a spike runs, the chapters it names are updated before any implementation
  depends on them.
- **A change that affects conformance changes the suite in the same commit**:
  vectors, transcripts, the mock or the harness.
- **Spec tooling shares no code with any implementation.** The suite's Go
  module uses the standard library alone, its CBOR, bech32 and
  ChaCha20-Poly1305 included, so it has no `go.sum` and no `vendor/`.
  Implementations may run its mock in their own tests, over the test seam and
  the mock's control socket.
- **Regenerate the vectors** with `go run ./vectors -age-keygen PATH` in the
  suite; the flake's check regenerates them and fails on any difference.
- **Until `age-plugin-fido2-rk-v1.0`**, a replaced requirement is removed from
  its chapter and listed in `books/age-plugin-fido2-rk/data/retired.kdl`. After
  it, replaced requirements move to the book's `CHANGELOG.md`.
- **The format is frozen from `age-plugin-fido2-rk-v1.0`.** Never change a
  frozen constant; add a version.
