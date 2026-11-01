<!-- SPDX-License-Identifier: CC0-1.0
  -- SPDX-FileContributor: Jaxxen & age-plugin-fido2-rk contributors
  -->

# Repositories

The book is the source. An implementation is compiled from it — today by a
model and a maintainer, later perhaps by stronger models or other people — and
the executable is compiled from the implementation. Each is a stage of the same
build, with its own lifetime: the book changes rarely and only with the
author's approval; an implementation may be regenerated wholesale whenever its
implementers or their tools improve.

So they live apart.

{{#quote Q-50db07}}

{{#option O-b4a572}}

{{#option O-56a7e0}}

{{#option O-3fe8e6}}

<!-- provenance pending -->

**RK-eng-869ce8** — The specification and the implementation are separate
repositories:

| Repository | Holds |
|---|---|
| `nixipi/nixipi-spec` | this book in `books/age-plugin-fido2-rk/`, its conformance suite in `conformance/age-plugin-fido2-rk/` (see [Conformance](conformance.md)), spec tooling, `SECURITY.md` |
| `nixipi/age-plugin-fido2-rk` | the Go implementation: what users install, matching the binary name, the Go module path and the flake input users write |

**RK-eng-d72f0b** — The implementation pins the specification as a flake input.
Its `flake.lock` records exactly which revision of the book it implements, and
`--version` reports that revision.

**RK-eng-9aa507** — An implementation conforms to the specification revision it
pins exactly when it passes that revision's conformance suite. Its own tests are
quality work, not proof of conformance.

That is what makes regenerating an implementation safe: whatever wrote it, the
same suite judges it.

**RK-eng-6fb49e** — Every change to behavior lands in the specification
repository first. The implementation follows by bumping its pin and passing the
suite at the new revision. A gap found while implementing is raised against the
specification, never filled in the implementation alone.

**RK-eng-e4a4c4** — Spec tooling shares no code with any implementation.

Independent code is the point: the vector generator, the mock authenticator and
the harness check implementations, so they must not share an implementation's
mistakes.

**RK-eng-c8e5c9** — Other implementations — in another language, or for another
platform — may pin the same specification and run the same suite. The author's
separate Android app uses this book as its reference, though its formats are its
own.

## Shared infrastructure

Every NixIPI repository needs the same machinery: a pipeline, dependency
updates, a GitHub mirror, releases.

{{#quote Q-2d82e0}}

{{#option O-e9e577}}

<!-- provenance pending -->

**RK-eng-0b141b** — Once the shared NixIPI infrastructure flake exists, each
repository takes its pipeline definition, Renovate configuration and release
job from it as a flake input, and keeps only project-specific glue: its build
and test commands, and (for the implementation) its specification pin. Files
generated from the input, such as `.gitlab-ci.yml`, are checked for freshness
in CI, so `ci.sh` still runs exactly what the pipeline runs.

**RK-eng-85d2d8** — Repository settings that are not files — push mirrors,
protected branches, runners, schedules — are declared from the infrastructure
project, not configured by hand.

Until that infrastructure exists, the per-repository definitions in
[Continuous integration](ci.md), [Dependencies](dependencies.md) and [Releases
and hosting](releases.md) apply as written.
