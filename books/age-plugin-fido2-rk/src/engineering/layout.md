<!-- SPDX-License-Identifier: CC0-1.0
  -- SPDX-FileContributor: Jaxxen & age-plugin-fido2-rk contributors
  -->

# Repository layout

Two repositories (see [Repositories](repositories.md)): the NixIPI spec, which
holds this book beside the other NixIPI books, and the implementation.

## The specification repository

{{#option O-b4a572}}

{{#option O-3fe8e6}}

{{#quote Q-c5c306}}

<!-- provenance pending -->

**RK-eng-1bbe2e** — Within `nixipi/nixipi-spec`, this book and its conformance
suite are laid out as follows:

```
books/age-plugin-fido2-rk/                 this book, its SECURITY.md and CHANGELOG.md
books/age-plugin-fido2-rk/data/retired.kdl spent identifier hexes
corpus/                                    the decisions every book quotes
conformance/age-plugin-fido2-rk/           the conformance suite:
  testdata/vectors/                        language-agnostic JSON test vectors
  testdata/transcripts/                    golden transcripts
  vectors/                                 the vector generator
  mock/                                    the mock authenticator behind the test seam
  harness/                                 the black-box harness and the contract suite
  nixos-tests/                             the virtual-key VM test
```

**RK-eng-713752** — The specification repository's flake exports the book, the
vectors, the transcripts, the mock, the harness and the VM test, so that an
implementation can run the suite from its pinned input.

## The implementation repository

{{#option O-56a7e0}}

<!-- provenance pending -->

**RK-eng-57195e** — `nixipi/age-plugin-fido2-rk` is laid out as follows:

```
flake.nix flake.lock go.mod go.sum vendor/ REUSE.toml
cmd/age-plugin-fido2-rk/      command dispatch, the commands and plugin.Main
internal/ctap/                the CTAP2 client: hidraw and test-seam transports,
                              CTAPHID, PIN/UV protocol 2, commands, device
                              selection, user verification
internal/ctap/mockkey/        starts the specification's mock for the
                              implementation's own tests
internal/rk/                  the format: derivation, encodings, wrap, unwrap
internal/attest/              attestation verification and trust anchors
internal/secmem/              secret buffers
internal/sandbox/             Landlock, dumpability, parent-death handling
testdata/fuzz/                fuzz corpora
.gitlab-ci.yml ci.sh renovate.json vulnix-whitelist.toml .gitleaks.toml .semgrep/
README.md SECURITY.md CHANGELOG.md AGENTS.md PLAN.md LICENSE LICENSES/
```

**RK-eng-94de37** — The implementation's flake takes the specification
repository as an input, and provides a release build and a test build that
honors the [test seam](conformance.md#the-test-seam).

**RK-eng-c6f198** — `vendor/` is committed, and the Nix package uses `vendorHash
= null`.

A vendor hash is something an update bot cannot recompute. With `vendor/`
committed, Renovate regenerates it with `go mod vendor` and there is no hash to
go stale (see [Dependencies](dependencies.md)).

**RK-eng-23e2e0** — The implementation's devShell sets `GOTOOLCHAIN=local` and
`GOEXPERIMENT=runtimesecret`, and pins every tool the implementation uses
through `flake.lock`: Go, gopls, golangci-lint, delve, age, rage, sops,
yubikey-manager, gosec, govulncheck, semgrep, gitleaks, reuse, vulnix, sbomnix,
cyclonedx-gomod, gocover-cobertura, shellcheck, nixpkgs-fmt and yq-go.

`GOTOOLCHAIN=local` stops Go from downloading an unpinned toolchain behind the
flake's back.

## Both repositories

<!-- provenance pending -->

**RK-eng-1433e9** — Every source file of the implementation carries an SPDX
header with `SPDX-License-Identifier: MIT`. Its `REUSE.toml` annotates generated
and comment-less files (`flake.lock`, `go.sum`, and `vendor/` with its modules'
own licenses), so `reuse lint` passes over the whole tree. The NixIPI spec
licenses this book and its conformance suite under CC0 1.0, by its own rules.

**RK-eng-1c05fc** — Both flakes support `x86_64-linux` and `aarch64-linux` and
format with `nixpkgs-fmt`. The implementation pins a NixOS release branch, and
moves to the next one once every tool the book names builds there.

On `nixos-unstable` in November 2026, semgrep and sbomnix did not build;
`nixos-26.05` builds every tool.
