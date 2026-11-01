<!-- SPDX-License-Identifier: CC0-1.0
  -- SPDX-FileContributor: Jaxxen & Acta contributors
  -->

# Provenance

Every normative statement in a book Acta serves says where it came from, and the
reader can check it.

## Three classes and a confidence

{{#option O-ab78a9}}

{{#quote Q-d43bb2}}

{{#option O-86051b}}

{{#derived D-42c5f4}}

{{#quote Q-a0bf10}}

{{#derived D-414e01}}

**A-corpus-4c5f15** — A quotation is the author's own words, class **Stated**.
A selected option is an option the author picked, class **Selected**, recorded
from the option's text, which the assistant wrote; it is never called a quote.
A derived statement is class **Derived**. Each carries a confidence of
**confirmed** or **unconfirmed**.

- **Stated**: a quotation of the author's own words, from what they typed.
- **Selected**: a selected option, recorded from the option's text, which the
  assistant wrote.
- **Derived**: a statement the assistant wrote and the author accepted. Nothing
  is quoted, because nobody said it.

## Whose words a key names

{{#quote Q-c5bd48}}

{{#quote Q-d43bb2}}

{{#derived D-42c5f4}}

**A-corpus-46f639** — A `Q-` key names the author's own words and nothing else.
An option they chose is a selected option under an `O-` key. Where a typed
answer picks an option and explains the choice, the two are recorded apart: the
choice as a selected option under `O-`, the reasoning as a quotation under `Q-`.

{{#quote Q-929676}}

**A-corpus-267ed8** — AI content never carries a `Q-` key, whoever sent it. A
pasted summary, a brief carried over from another session or a document
generated elsewhere arrives in the author's message but is not the author's
writing. A fact that exists only in such material is put to the author as a
statement, and their acceptance is recorded as a derived statement.

## Derived statements

{{#quote Q-925711}}

**A-corpus-c70c49** — A derived statement is recorded in the corpus file of the
conversation that accepted it, under a `D-` key, together with the statement as
the author read it, its confidence, and the answer that accepted it. A chapter
cites it with `\{{#derived <key>}}`.

{{#option O-dcdddd}}

{{#quote Q-a0bf10}}

{{#derived D-414e01}}

{{#quote Q-1ac537}}

{{#quote Q-a0bf10}}

{{#derived D-1e61a5}}

{{#quote Q-8c157b}}

**A-corpus-c6c2af** — A confidence of **confirmed** names the answer that
confirmed the statement in the words recorded. A derived statement the author
has not answered, has answered in other words than the ones recorded, or has not
seen at all is **unconfirmed**.

The record is what makes the class checkable. `acta verify` proves the accepting
answer exists in the archive, so a derived statement is never only the
assistant's word that the author agreed.

## The latest statement governs

{{#quote Q-78f441}}

Where a decision was restated later, the book is written from the later
statement. A conversation revises positions and settles names after describing
the things they name, so an early framing is not evidence against a clearer one
an hour on. This is a rule for whoever writes the book; Acta cannot check it.

## Honesty about the format

{{#quote Q-446129}}

A book Acta serves explains its format in a chapter of its own and carries an AI
notice at the foot of every page. The notice text is the book's to set; see
[Theme](../render/theme.md).
