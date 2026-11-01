<!-- SPDX-License-Identifier: CC0-1.0
  -- SPDX-FileContributor: Jaxxen & age-plugin-fido2-rk contributors
  -->

# Identifiers

Every identifier in this book is checked by [Acta](https://gitlab.com/nixipi/acta),
and all of them draw from one pool of six hexadecimal digits.

| Prefix | Names | Indexed by |
|---|---|---|
| `RK-<area>-<6 hex>` | a requirement a conformant plugin satisfies | [Requirement index](../reference/requirements.md) |
| `C-<6 hex>` | a commitment the project makes to someone outside it | [Commitment index](../reference/commitments.md) |
| `Q-<6 hex>` | the author's own words | [Quote index](../reference/quotes.md) |
| `O-<6 hex>` | the text of an option the author chose | [Option index](../reference/options.md) |
| `D-<6 hex>` | a statement the assistant wrote and the author accepted | [Derived index](../reference/derived.md) |

## The hex is the identity

The six hexadecimal digits are allocated at random, are unique across the whole
book and its corpus, and are never reused once retired, so matching on the six
digits alone is unambiguous everywhere.

The area label is mutable and decorative. A requirement that moves between parts
keeps its identity, and a reference carrying a stale label is a repair, not a
different requirement; `acta check` reports it as exactly that.

| Area | Covers |
|---|---|
| `model` | foundations, goals, threat model |
| `format` | credentials, derivation, recipients, stanzas, identities, versioning |
| `ctap` | the CTAP2 client, device selection, user verification, flows, cancellation |
| `attest` | attestation verification, policy, anchoring |
| `host` | no persistence, memory, process hardening |
| `platform` | platform sets, Linux, Windows, macOS |
| `cli` | commands, plugin mode, messages, environment, transcripts |
| `integ` | age, rage, sops, sops-nix, installation |
| `eng` | layout, testing, CI, dependencies, releases, hosting |

## Writing one

Write a new requirement with a placeholder, cite its provenance above it, and
let Acta allocate the hex:

```
**RK-<area>-??????** — The statement.
```

```
acta allocate
acta check
```

`acta check` refuses an unallocated placeholder, a duplicate hex, a reference to
an undefined identifier, a stale area label, an unknown area, a definition with
no provenance in its section, and any hex listed in [Retired
identifiers](../reference/retired.md).

## Retirement

Until the first specification release, a replaced requirement is simply removed
from its chapter, and its identifier is added to `docs/data/retired.kdl` so its
hex is never worn again. From the first specification release, changes follow
[Changing the book](changes.md).
