<!-- SPDX-License-Identifier: CC0-1.0
  -- SPDX-FileContributor: Jaxxen & Acta contributors
  -->

# Repository

Acta's code lives in its own repository, hosted like the other NixIPI projects,
and this book lives in the NixIPI spec beside the other NixIPI books.

{{#option O-7ae46f}}

{{#option O-ca4d8d}}

{{#option O-66710b}}

{{#option O-a88644}}

{{#quote Q-9e1452}}

{{#derived D-3cee1f}}

{{#option O-e16ae4}}

**A-project-7f6b52** — Acta writes no license of its own choosing. Its code is
licensed MIT, except its theme sources, which are dedicated to the public domain
under CC0 1.0 so that a book may carry them under any terms.

{{#option O-e5e4e0}}

{{#quote Q-aa9480}}

**A-project-7cd84f** — The canonical repository is `github.com/nixipi/acta`.
Contributions and reports go there.

The repositories moved there in December 2026, and have no mirrors.

{{#option O-ca4d8d}}

**A-project-abd6c6** — Every commit is made and signed by its author. An
assistant proposes commits and never creates them.

{{#quote Q-119254}}

{{#option O-d085ed}}

{{#option O-0925b3}}

{{#quote Q-15291d}}

{{#quote Q-c5c306}}

**A-project-263b92** — This book is in the NixIPI spec,
`github.com/nixipi/nixipi-spec`, at `books/acta/`, beside the other NixIPI
books. Acta's repository holds its code.

**A-project-796d49** — This book is CC0 1.0, as every file in the NixIPI spec
is. Acta's code keeps its own license, set out above.

**A-project-c8ff61** — Acta serves the books of the NixIPI spec: its own,
Nihil's and age-plugin-fido2-rk's.

## What Acta checks, and what it leaves

{{#option O-cc73d0}}

**A-project-dc3775** — Acta checks provenance, identifiers and its theme, and
nothing else about a repository. SPDX headers and commit scopes stay with each
repository's own lints until NixIPI's shared infrastructure takes them.

## What Acta replaced

Acta began as Nihil's `nihil-corpus` and `nihil-mdbook`, its theme's provenance
script, and the identifier scripts of Nihil and the age-plugin-fido2-rk
specification. Run against a copy of Nihil's book, with its corpus and data
layer migrated to KDL, `acta check` reports what those tools report, and
`mdbook-acta` renders the same pages except that each index entry now links to
its definition.
