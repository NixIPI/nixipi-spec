<!-- SPDX-License-Identifier: CC0-1.0
  -- SPDX-FileContributor: Jaxxen & age-plugin-fido2-rk contributors
  -->

# Continuous integration

## Principle

{{#option O-585b5f}}

<!-- provenance pending -->

**RK-eng-de919c** — Every check is a `script:` in `.gitlab-ci.yml` that runs
`nix develop --command …`, `nix build` or `nix flake check`, with every tool
pinned by `flake.lock`. CI, `ci.sh` and a developer's shell run identical tool
versions.

**RK-eng-865ead** — The pipeline uses none of GitLab's template scanners.

They run in Docker images that `ci.sh` cannot run locally, and their dashboards
need GitLab Ultimate; Dependency Scanning is Ultimate-only anyway. Where a tool
can write a GitLab report format, the job still attaches it as an artifact
report (semgrep's GitLab SAST output, gitleaks' secret-detection JSON, Cobertura
coverage), so the data is there if the project ever moves to a paid tier.

## Runner

{{#quote Q-8ad24f}}

{{#quote Q-cf3a44}}

<!-- provenance pending -->

**RK-eng-92009e** — Jobs run on a NixIPI group runner on the author's NixOS
machine (`services.gitlab-runner`), with the shell executor, as a dedicated
`gitlab-runner` system user, tagged `nix` and `kvm`, with untagged jobs
disabled.

GitLab's free tier offers 400 compute minutes a month per group, shared with
every NixIPI project; a Nix pipeline of this size uses several dozen minutes per
run. The shell executor shares the machine's warm Nix store, so pipelines take
minutes rather than tens of them.

**RK-eng-c79298** — The runner user is not in `nix.settings.trusted-users` (a
trusted user is root-equivalent); its service runs with `ProtectHome`,
`PrivateTmp`, `NoNewPrivileges` and write access limited to its builds
directory; and it is in no device group.

Not being a logged-in seat user, the runner gets no `uaccess` grant, so it
cannot reach the author's security key. Renovate's merge requests run updated
third-party code on this machine, which is why this hardening matters.

**RK-eng-bd10b8** — Pipelines for merge requests from forks never run on this
runner. Running a fork's pipeline in the parent project is never done for
untrusted forks.

**RK-eng-ac7c26** — Jobs declare capability tags only (`nix`, `kvm`), never a
host, and retry on `runner_system_failure`. Moving to other runners later
changes no job.

Spot-instance cloud runners (AWS, with nested virtualization for the VM test)
are planned in a separate `nixipi/ci-infra` project; see
[Deferred](../roadmap/deferred.md).

## Jobs

{{#quote Q-315390}}

{{#option O-4b73b2}}

<!-- provenance pending -->

**RK-eng-751b2b** — The implementation's pipeline has these stages and jobs:

| Stage | Jobs |
|---|---|
| lint | `lint:go` (golangci-lint, including staticcheck and errcheck), `lint:format` (gofmt, nixpkgs-fmt), `lint:reuse`, `lint:shell` (shellcheck), `lint:flake` (`nix flake check`), `lint:vendor` (`go mod vendor` leaves no diff) |
| test | `test:unit` (with `-race`; Cobertura coverage), `test:fuzz-smoke`, `test:conformance` (the specification's harness at the pinned revision, against this repository's release and test builds) |
| sast | `sast:gosec`, `sast:semgrep`, `sast:secrets` (gitleaks over the full history) |
| build | `build:x86_64` (`nix build`), `build:repro` (`nix build --rebuild`) |
| vuln | `vuln:go` (govulncheck), `vuln:nix` (vulnix), `vuln:sbom` (cyclonedx-gomod, sbomnix) |
| dast | `dast:vm` (the specification's virtual-key VM test; tags `nix` and `kvm`) |
| release | tags only: the release |

**RK-eng-6ee1be** — The NixIPI spec's pipeline checks this book with the jobs
it runs for every book: `acta check` (provenance, identifiers, the requirement
list), the notices, the flake, and the site build, whose warnings fail it. Once
the conformance suite exists, it adds `lint:vectors` (the generator reproduces
the committed vectors) and `test:contract` (the contract suite against the
mock).

**RK-eng-9baac3** — A failing `test:conformance` blocks an implementation merge
request, including one that only bumps the specification pin.

**RK-eng-057f21** — `sast:semgrep` runs with `--metrics=off` and with rules
vendored in `.semgrep/`.

semgrep's registry rules are fetched from the network at run time, unpinned, and
semgrep sends telemetry by default.

**RK-eng-668b56** — A SAST or secret-detection finding fails the pipeline unless
it is baselined in the repository with a justification: a `#nosec` comment with
its reason, or a `.gitleaks.toml` allowlist entry. `vendor/` is excluded from
gosec, semgrep and gitleaks.

{{#option O-eb5e99}}

**RK-eng-a12834** — `sast:secrets` also fails on any UUID, and on any hex string
of 32 digits that follows the word `aaguid`, in the tree or its history, so
that no AAGUID enters the repository (see
[Verification](../attestation/verification.md#trust-anchors)). The generated
`sbom/`, which git ignores, is the only path these rules allow.

An AAGUID hidden inside binary data, such as captured authenticator data, still
needs review.

**RK-eng-b1dee7** — `vuln:go` fails only on vulnerabilities reachable from the
plugin's code. `vuln:nix` scans the *build* closure — the Go toolchain and build
inputs — with entries in `vulnix-whitelist.toml` each carrying a reason and an
expiry date.

The plugin is a static binary with no runtime closure, so the build closure is
what actually produces it. govulncheck covers the Go standard library.

**RK-eng-5520cd** — Until the NixIPI group runner exists, GitLab runs no
pipeline: the pipeline's `workflow` rules create none, `.gitlab-ci.yml` keeps
every job, and `ci.sh` runs them locally.

A pipeline nothing can run fails every push. Keeping the jobs in the file keeps
`ci.sh` and the pipeline one list, so turning pipelines on changes only the
`workflow` rules.

**RK-eng-9b2087** — Once the runner exists, a nightly schedule runs the vuln and
dast stages and 10-minute fuzzing, and `workflow: rules` run merge-request
pipelines when a merge request exists and branch pipelines otherwise, never
both.

New vulnerabilities appear against unchanged code, so the scans cannot depend on
someone pushing.

## ci.sh

{{#quote Q-315390}}

<!-- provenance pending -->

**RK-eng-3858ab** — `ci.sh` runs, locally, exactly the jobs `.gitlab-ci.yml`
defines whose tags this machine provides, by extracting each job's `script:`
with `nix run --inputs-from . nixpkgs#yq-go`. No check is defined in `ci.sh`
itself.

**RK-eng-fd1302** — `ci.sh` provides the tag `nix` always and `kvm` when
`/dev/kvm` is writable. It skips jobs carrying `rules:` and lists every skipped
job at the end.

**RK-eng-7d4329** — When `.gitlab-ci.yml` differs from `origin/main`, `ci.sh`
shows the commands it would run and requires confirmation; run
non-interactively, it refuses.

An unreviewed edit to the pipeline must not run as the user without their seeing
it.

**RK-eng-8173cc** — `ci.sh --hardware` appends the [hardware
suite](testing.md#conformance-hardware).

A sketch of the job selection, in yq-go's expression language (which differs
from jq's: `tag == "!!map"` instead of `type == "object"`, `has()` instead of
truthiness, `+` instead of string interpolation):

```bash
jobs() { nix run --inputs-from . nixpkgs#yq-go -- eval "$1" "$pipeline"; }
job='to_entries | .[] | select(.key | test("^[.]") | not)
     | select(.value | tag == "!!map") | select(.value | has("script"))'
local_tags='["nix"]'
here='(.value.stage | test("^(lint|test|sast|build|vuln|dast)$"))
      and (.value | has("rules") | not)
      and (((.value.tags // []) - '"$local_tags"') | length == 0)'
```

`local_tags` gains `"kvm"` when `/dev/kvm` is writable. `^[.]` rather than `^\.`
sidesteps yq-go's string escaping. The expressions are tested against the real
pipeline when it is written.
