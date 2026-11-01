<!-- SPDX-License-Identifier: CC0-1.0
  -- SPDX-FileContributor: Jaxxen & age-plugin-fido2-rk contributors
  -->

# Changing the book

- **A behavior change lands in the book first**, in the specification
  repository, before any implementation follows it by bumping its pin.
- **A change that affects conformance changes the suite in the same commit**:
  vectors, transcripts, the mock or the harness.
- **A gap found while implementing** is raised and written here; it is not
  decided silently in the code.
- **A spike that fails** changes the chapters it names before any code depends
  on them.
- **An open question that is ruled on** is deleted from [Open
  questions](../reference/open-questions.md), and the chapter is changed if the
  ruling differs from what the book assumed.

## Before the first specification release

A replaced requirement is removed from its chapter and its identifier retired
(see [Identifiers](identifiers.md#retirement)). The format may change without a
version bump (see [Versioning](../format/versioning.md)).

## From the first specification release

A replaced requirement leaves its chapter and moves to the specification's
`CHANGELOG.md`, carrying its identifier, its text, what replaced it and why.
Format changes follow the [format freeze](../format/versioning.md): a new
version, with every earlier version still decryptable.
