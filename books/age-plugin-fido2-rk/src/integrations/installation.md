<!-- SPDX-License-Identifier: CC0-1.0
  -- SPDX-FileContributor: Jaxxen & age-plugin-fido2-rk contributors
  -->

# Installation

age finds plugins on `PATH`, so installing the plugin means putting the binary
there.

## Nix

{{#quote Q-2026b8}}

<!-- provenance pending -->

**RK-integ-9e51ef** — The flake exports `packages.<system>.default` (the plugin,
`meta.mainProgram = "age-plugin-fido2-rk"`) and `overlays.default` (adding
`pkgs.age-plugin-fido2-rk`).

**RK-integ-7fd8fb** — The package is built with `buildGoModule`, the committed
`vendor/` directory and `vendorHash = null`, `CGO_ENABLED=0` and
`GOEXPERIMENT=runtimesecret`. The result is a static binary with no runtime
dependencies, which includes no reference to the Nix store but its own path.

```nix
inputs.age-plugin-fido2-rk.url = "github:nixipi/age-plugin-fido2-rk";
inputs.age-plugin-fido2-rk.inputs.nixpkgs.follows = "nixpkgs";
```

| Method | Works with `age -d -j fido2-rk` |
|---|---|
| `nix run …` | the plugin's own commands only; age needs it on `PATH` |
| `nix shell …` | yes, with your own age |
| a devShell's `packages` | yes |
| `home.packages` (home-manager, on NixOS or another distribution) | yes |
| `environment.systemPackages` | yes |

{{#quote Q-aa9480}}

**RK-integ-5fe8ad** — The project ships no wrapper bundling age with the plugin.
`nix shell github:nixipi/age-plugin-fido2-rk nixpkgs#age -c age -d -j fido2-rk
FILE` serves one-off use at the same cost.

## Release binaries

{{#quote Q-22028e}}

<!-- provenance pending -->

**RK-integ-67c3c0** — Each release carries static `linux-amd64` and
`linux-arm64` binaries (arm64 marked untested), SBOMs, and a `SHA256SUMS` file
signed with the author's SSH signing key. The README shows how to verify it:

```
ssh-keygen -Y verify -f allowed_signers -I <signer> -n file -s SHA256SUMS.sig < SHA256SUMS
sha256sum -c SHA256SUMS
```

Builds are reproducible, so the README also shows how to rebuild a release with
Nix and compare its hash.

## go install

<!-- provenance pending -->

**RK-integ-d0eed1** — The README documents `GOEXPERIMENT=runtimesecret go
install
github.com/nixipi/age-plugin-fido2-rk/cmd/age-plugin-fido2-rk@<version>`, which
needs only Go 1.26 or later and no system libraries.

A build without the environment variable still works, but says so on every run
(see [Memory](../host/memory.md#go-heap-copies)).

## Device access

On systemd systems the logged-in user can already reach FIDO devices; see
[Linux](../platforms/linux.md#device-access).
