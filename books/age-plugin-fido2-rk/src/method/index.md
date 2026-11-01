<!-- SPDX-License-Identifier: CC0-1.0
  -- SPDX-FileContributor: Jaxxen & age-plugin-fido2-rk contributors
  -->

# Method

How this book is written and changed. Method describes the book rather than the
plugin, so it carries no requirements; the commitments in [Security
disclosure](security.md) are the exception, because they bind the project.

## Specification first

The book is the source. An implementation is compiled from it — by whoever and
whatever implements it at the time — and the executable from the
implementation. So the book is kept apart from any implementation, in its own
repository, with the conformance suite that judges implementations (see
[Repositories](../engineering/repositories.md)).

If an implementer needs a fact the book does not contain, that is a gap in the
book. It is raised here, written here, and only then implemented. It is never
filled silently in an implementation.

## What is normative

A paragraph opening with a bolded identifier is a requirement (`RK-…`) or a
commitment (`C-…`). Everything else is rationale, examples or guidance. Where
rationale and a requirement disagree, the requirement governs and the rationale
is wrong.

The [transcripts](../interface/transcripts.md) and the
[constants](../reference/constants.md) are normative through the requirements
that point at them.

## Provenance

The prose in this book is AI-written; the decisions are the author's. Every
requirement and commitment says where it came from, and
[Acta](https://gitlab.com/nixipi/acta) checks that it does:

- **Stated**: the author's own words, quoted from the design conversation.
- **Selected**: an option the author chose, quoted from the option's text, which
  the assistant wrote.
- **Derived**: a statement the assistant wrote and the author confirmed,
  recorded against the answer that confirmed it, word for word as they read it.

Quotations and derived statements live in `docs/corpus/`, one file per
conversation, and a chapter cites them by key. A section whose provenance is
still being recorded is marked `provenance pending` in its source, and
`acta check` reports how many definitions remain. Where a decision was made
without the author, [Open questions](../reference/open-questions.md) lists it
until it is ruled on.

## Unverified facts

A paragraph opening *Pending spike* depends on a fact not yet checked against
real hardware or software. The [verification spikes](../reference/spikes.md) say
what each checks and what changes if it fails.

- [Identifiers](identifiers.md)
- [Changing the book](changes.md)
- [Security disclosure](security.md)
- [SECURITY.md](security-policy.md)
