<!-- SPDX-License-Identifier: CC0-1.0
  -- SPDX-FileContributor: Jaxxen & Nihil contributors
  -->

# Security disclosure

Nihil is a policy enforcement point. A flaw that lets a subject reach past what
policy declared into it is not a bug in a feature — it is the failure of the
thing the project exists to do, and reports of one are wanted.

{{#option O-4e4a6c}}

{{#option O-d6341a}}

This chapter specifies the process. [`SECURITY.md`](security-policy.md) is what
a reporter actually reads. It lives beside this book in the NixIPI spec, and
Nihil's repository carries a short `SECURITY.md` at its root that points to it
and repeats the key's identity and fingerprints. What follows is what the policy
promises and why.

## What counts as a vulnerability

**A report is in scope when a subject obtained something policy never declared
into it, or when the model was weakened without the line that weakens it being
written.** The [threat model](../foundations/threat-model.md) is the full
boundary, and it governs: a flaw inside a subject that declared
[`unconfined`](../foundations/unconfined.md), a kernel bug beneath the shared
boundary, or a cost this book already
[accepted](../roadmap/accepted-costs.md) is not a vulnerability in Nihil.

## How to report

{{#quote Q-824033}}

**C-3cef44** — Reports are sent encrypted to the project's published key. A
reporter who cannot use GPG sends a plaintext message that states a
vulnerability exists, why GPG was not usable, and asks which alternative channel
to use — carrying no details of the flaw itself.

The plaintext message is first contact, not the report. Naming the flaw in it
would defeat the reason the channel exists, so the process asks for a channel
first and the details second. Nothing is filed unprompted on the GitHub mirror
when it exists.

**C-669521** — The published key, its identity and both fingerprints are carried
in `SECURITY.md`. A reporter verifies the fingerprint rather than the armored
block.

{{#quote Q-0631a8}}

{{#option O-dc8205}}

**C-0c2dce** — Replacing the key is a change to this book, published in a commit
signed with the author's SSH commit-signing key. `SECURITY.md` tells reporters to
take the current key from the live repository, and to treat a key changed in a
commit not signed that way as a reason for suspicion.

## What a reporter can expect

{{#quote Q-8f624d}}

**C-284b18** — There is no time-to-resolution commitment. Reports receive the
maintainer's best effort, and the commitment will be revisited if Nihil gains
real adoption.

This is stated rather than dressed up. Nihil is unpaid work by one person with
no user base beyond its author, and a response window published under those
conditions would be a number nobody could keep. What the reader is owed instead
is the reason to expect a fix anyway: the author uses Nihil daily, so a flaw in
it is a flaw in their own desktop.

**C-6cb310** — No released version is supported, because there is no released
version. A supported-version policy arrives with the first release.

## Disclosure

{{#option O-0c64c7}}

{{#quote Q-bc65ff}}

**C-0ebec6** — A report stays private for 90 days from receipt, or until a fix
ships, whichever comes first. After that the reporter may publish regardless of
the state of the fix.

The deadline binds the maintainer, not the reporter. Ninety days without a fix
on a project this size means the project has been archived or handed on, and in
either case the person holding the report should not be the one kept quiet.

## The public record

{{#option O-8774d9}}

{{#option O-2111be}}

**Every fixed flaw is recorded three times over:** a published GitLab security
advisory, a CVE requested from MITRE, and an entry in the
[Changelog](../changelog/index.md). Nihil is meant to be packaged, and
distribution security trackers key on CVEs rather than on repositories.

The Changelog stays empty until Nihil first runs, and that holds here as it
does for requirements: a flaw fixed before then is recorded in its advisory and
its CVE, and its Changelog entry waits. [Retirement](identifiers.md#retirement)
carries the decision.

**The advisory and the Changelog entry name the reporter,** unless the reporter
asks not to be named. Credit is most of what this work pays.

## Commitments

Each `C-` identifier above is a promise to somebody outside the project rather
than something an implementer builds, which is why it carries an identifier of
its own: a promise that changes should be visible as a promise that changed.
One that changes is retired or superseded exactly as a requirement is, and they
are listed in the [commitment index](../reference/commitments.md).
