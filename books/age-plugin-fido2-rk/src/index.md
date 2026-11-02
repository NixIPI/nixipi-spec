<!-- SPDX-License-Identifier: CC0-1.0
  -- SPDX-FileContributor: Jaxxen & age-plugin-fido2-rk contributors
  -->

# age-plugin-fido2-rk

An [age](https://age-encryption.org) plugin whose keys live on a FIDO2 security
key as **resident (discoverable) credentials**. Because the key itself can list
the credentials it holds, decryption needs **no identity file**:

```
age -d -j fido2-rk secrets.age
```

Encryption needs no key at all: a recipient is an ordinary public key,
post-quantum by default, and anyone can encrypt to it.

## How to read this book

**This is a specification, not documentation of existing code.** The plugin is
compiled from this book, and the executable from the plugin. The book lives in
the NixIPI spec, beside the conformance suite that judges implementations;
implementations live in repositories of their own and pin a revision of it. A
behavior change lands here first, before anything implements it.

The test of the book is whether a competent implementer who never saw the
conversations behind it could build a conformant plugin from these pages alone.
Anything the plugin does that is *not* derivable from here is a gap in the book,
not a detail left to the code.

Normative statements carry an identifier, set in bold at the head of their
paragraph:

{{#quote Q-50db07}}

<!-- provenance pending -->

**RK-model-f63e31** — Every behavior of the plugin that is observable by a user,
by another program, or on the authenticator is specified in this book. Behavior
that is not specified here is a defect in the book, and is fixed here before it
is implemented.

Everything around an identified statement is rationale. Where the two disagree,
the identified statement governs and the rationale is wrong.

A paragraph that opens with *Pending spike* depends on a fact that has not yet
been verified against real hardware. The [verification
spikes](reference/spikes.md) say what each one checks and what changes if it
fails.

## The parts

- **[Foundations](foundations/index.md)** — what the plugin is for, what it
  defends against, and the words the rest of the book uses.
- **[Format](format/index.md)** — every byte that leaves the plugin: credential
  metadata on the key, key derivation, recipients, stanzas, identities.
- **[Authenticator](authenticator/index.md)** — how the plugin talks to the
  security key, from finding it to canceling a request.
- **[Attestation](attestation/index.md)** — proving a credential lives on
  genuine hardware.
- **[Host security](host/index.md)** — what the plugin guarantees about the
  machine it runs on: no persistence, memory hygiene, a sandboxed process.
- **[Platforms](platforms/index.md)** — Linux, and what is reserved for Windows
  and macOS after v1.
- **[Interface](interface/index.md)** and
  **[Integrations](integrations/index.md)** — what a user types and sees, and
  how age, rage, sops and sops-nix fit in.
- **[Engineering](engineering/index.md)** — the two repositories, conformance,
  tests, CI, releases.
- **[Guides](guides/index.md)** — the user-facing walkthroughs, built from the
  normative chapters.
- **[Reference](reference/index.md)**, **[Roadmap](roadmap/index.md)** and
  **[Method](method/index.md)** — indexes, deferred work, and how this book is
  written and changed.

## Honesty

The prose in this book was written with AI assistance from recorded design
conversations. The decisions are the author's: a requirement's section quotes
the author's words, the option the author chose, or the statement the author
confirmed, each marked as such and checked against the conversation it came
from. Many requirements still wait for that: where a section cites no decision,
read its requirements as the book's proposal, not yet the author's ruling. The
notice at the foot of every page says who wrote what.

The decisions that were made without the author, because the conversation did
not settle them, are listed in [Open questions](reference/open-questions.md)
until the author rules on them.

## Status

Pre-implementation. The book is complete enough to build v1 from; no
implementation exists yet, and neither does the conformance suite's code. The
[verification spikes](reference/spikes.md) run first, since any of them can
change a chapter.
