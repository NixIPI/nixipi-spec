<!-- SPDX-License-Identifier: CC0-1.0
  -- SPDX-FileContributor: Jaxxen & age-plugin-fido2-rk contributors
  -->

# Security disclosure

This chapter specifies the disclosure process.
[`SECURITY.md`](security-policy.md) is what a reporter actually reads, and it is
the same file the repository shows at its root.

The process is the author's established one, shared with their other projects
and adapted to this plugin's scope.

## What counts as a vulnerability

A report is in scope when it breaks a guarantee of the [threat
model](../foundations/threat-model.md) or of [Host security](../host/index.md),
or shows a recipient that its credential cannot decrypt. The threat model is the
full boundary, and the costs this book already
[accepts](../roadmap/accepted-costs.md) are not vulnerabilities.

## How to report

{{#option O-5dad69}}

{{#quote Q-76b05e}}

{{#option O-94b729}}

<!-- provenance pending -->

**C-d6ebb1** — Reports are sent encrypted to the project's published key. A
reporter who cannot use GPG sends a plaintext message that states a
vulnerability exists, why GPG was not usable, and asks which alternative channel
to use — carrying no details of the flaw itself.

**C-1fcdae** — The published key, its identity and both fingerprints are carried
in `SECURITY.md`. A reporter verifies the fingerprint rather than the armored
block.

**C-f6e91e** — Replacing the key is an amendment to this book, landing in a
commit signed with the author's SSH commit-signing key, as every commit is.
`SECURITY.md` tells reporters to take the current key from the live repository,
and to weigh whether the account could have been compromised before trusting a
key that changed.

## What a reporter can expect

{{#option O-5dad69}}

<!-- provenance pending -->

**C-2cae2c** — There is no time-to-resolution commitment. Reports receive the
maintainer's best effort, and the commitment will be revisited if the plugin
gains real adoption.

**C-3aa81e** — No released version is supported, because there is no released
version. A supported-version policy arrives with the first release.

## Disclosure

{{#option O-5dad69}}

<!-- provenance pending -->

**C-d68818** — A report stays private for 90 days from receipt, or until a fix
ships, whichever comes first. After that the reporter may publish regardless of
the state of the fix.

## The public record

{{#option O-5dad69}}

<!-- provenance pending -->

**C-c42c8e** — Every fixed flaw is recorded in a published GitHub security
advisory, a CVE requested from MITRE, and an entry in `CHANGELOG.md`. The
advisory and the changelog entry name the reporter, unless the reporter asks not
to be named.
