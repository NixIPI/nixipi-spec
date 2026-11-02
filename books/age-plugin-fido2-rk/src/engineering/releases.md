<!-- SPDX-License-Identifier: CC0-1.0
  -- SPDX-FileContributor: Jaxxen & age-plugin-fido2-rk contributors
  -->

# Releases and hosting

## Specification releases

{{#option O-f590bb}}

<!-- provenance pending -->

**RK-eng-9aed3f** — This book is released by signed tags of the form
`age-plugin-fido2-rk-vMAJOR.MINOR` in the NixIPI spec. A minor release adds or
clarifies without changing what an existing conformant implementation does; a
major release changes required behavior. The format freeze is tied to the first
specification release (see [Versioning](../format/versioning.md)).

## Implementation releases

<!-- provenance pending -->

**RK-eng-b1e05e** — An implementation release is a signed tag (`git tag -s`).
The tag pipeline creates the GitLab release with `glab release create`, carrying
the CHANGELOG section for the version, the specification revision it conforms
to, the SBOMs, static `linux-amd64` and `linux-arm64` binaries (arm64 marked
untested), and a `SHA256SUMS` file with its SSH signature.

**RK-eng-31b6f9** — Implementation releases follow semantic versioning. A
release is only tagged from a revision that passes the conformance suite of the
specification release it pins.

**RK-eng-b323a0** — Builds are reproducible. `build:repro` rebuilds every
pipeline's output and fails if it differs, and the README shows how to rebuild a
release and compare.

Nix users pin the flake by revision and need neither the binaries nor the
checksums.

## Hosting

{{#quote Q-732ca5}}

<!-- provenance pending -->

**RK-eng-0e98ab** — Both repositories are canonical on gitlab.com under
`nixipi`, public, with `main` protected. "Pipelines must succeed" is enabled once
the NixIPI group runner exists.

**RK-eng-d63138** — Each has a push mirror of its protected branches on
github.com under the same name. A mirror's description points to GitLab; issues,
wiki and Actions are disabled; a pull-request template and the README direct
contributors to GitLab; Dependabot alerts and private vulnerability reporting
are enabled.

**RK-eng-cdb16e** — Each mirror pushes with a fine-grained GitHub token limited
to that repository's contents. Token expiry dates are recorded in each
repository's `AGENTS.md` until the shared infrastructure declares the mirrors
(see [Repositories](repositories.md#shared-infrastructure)).

A mirror whose token has expired fails silently.

## Commits

{{#quote Q-76b05e}}

<!-- provenance pending -->

**RK-eng-737695** — Commits and tags are signed with the author's SSH signing
key, so they are made by the author. An assistant proposes commit messages and
never runs `git commit`, `git tag -s` or any command that rewrites signed
history.

**RK-eng-913570** — Specification changes land in the specification repository
before the implementation commit that implements them.
