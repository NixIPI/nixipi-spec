<!-- SPDX-License-Identifier: CC0-1.0
  -- SPDX-FileContributor: Jaxxen & age-plugin-fido2-rk contributors
  -->

# Dependencies

## Runtime dependencies

{{#quote Q-5269c6}}

<!-- provenance pending -->

**RK-eng-0ce88a** — The plugin's Go dependencies are limited to:
`filippo.io/age` (the plugin framework and all age cryptography),
`golang.org/x/sys` (system calls), `golang.org/x/crypto` where the standard
library lacks a primitive (ChaCha20-Poly1305 for symmetric stanzas),
`github.com/fxamacker/cbor` (CTAP encoding), and a Landlock binding
(`github.com/landlock-lsm/go-landlock` or direct system calls). Test-only
dependencies (testscript) are not linked into the binary.

Adding a runtime dependency is a change to this chapter first.

**RK-eng-6e4f52** — Spec tooling (the vector generator, the mock and the
harness) has dependencies of its own, pinned by the specification repository's
flake and shared with no implementation (see
[Repositories](repositories.md)).

## Updates

{{#quote Q-315390}}

<!-- provenance pending -->

**RK-eng-1a254d** — Dependency updates come from Renovate, run by a scheduled
pipeline with nixpkgs' `renovate`, authenticated as a dedicated bot user with
the Developer role. Its token is a masked, protected CI variable.

Dependabot does not exist on GitLab, and the GitHub mirror is read-only.
GitLab.com's free tier may not offer project or group access tokens; a bot user
works either way. Which applies is checked when the pipeline is set up.

**RK-eng-afcd24** — Renovate manages `gomod` (with `gomodTidy`; it regenerates
the committed `vendor/` itself) and `nix` (`lockFileMaintenance`, weekly).

**RK-eng-235955** — Nothing that ships is merged automatically. Go modules and
nixpkgs updates wait for review, and for `minimumReleaseAge` of three days.
Updates to `filippo.io/age` are always flagged for review.

For a security tool, Go modules and nixpkgs are the supply chain, and three days
lets a compromised release be noticed by somebody else first.

**RK-eng-29881f** — The GitHub mirror's Dependabot alerts stay on, as a passive
second signal. GitHub Actions stay off there, so the mirror never runs a second,
divergent CI.
