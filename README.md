<!-- SPDX-License-Identifier: CC0-1.0
  -- SPDX-FileContributor: Jaxxen & NixIPI Spec contributors
  -->

# NixIPI Spec

The specifications NixIPI's programs are built from. Each program has a book
here, and its implementation lives in a repository of its own and pins a
revision of this one. NixIPI reads two ways, both meant: Identity & Policy
Infrastructure, and Identity, Policy, & Infrastructure, with Nix.

Every requirement in a book carries the decision it rests on, quoted from the
conversation that made it, and every book lists its requirements in
`requirements.json` for an implementation's CI to gate on.

## Books

| Book | Specifies |
|---|---|
| [Acta](books/acta/) | The tooling that lets a specification quote the decisions it rests on |
| [Nihil](books/nihil/) | A tiling Wayland compositor that is its own policy enforcement point |
| [age-plugin-fido2-rk](books/age-plugin-fido2-rk/) | An age plugin whose keys live on a FIDO2 security key as resident credentials |

## Building

```
nix run
nix build .#site
nix build .#acta
nix build .#nihil
nix build .#age-plugin-fido2-rk
nix run .#serve -- acta
```

`nix run` builds every book and serves them together on
`http://127.0.0.1:3000/`, with links between books working. `.#serve` serves one
book from the working tree and reloads it on every change; links to other books
do not resolve there.

## Security

See [`SECURITY.md`](SECURITY.md). Please do not report vulnerabilities in public
issues.

## Contributing

The canonical repository is
[github.com/nixipi/nixipi-spec](https://github.com/nixipi/nixipi-spec).

This repository moved from GitLab to GitHub. CI is pending migration; when it migrates, this line and `.gitlab-ci.yml` will be removed.

## License

CC0 1.0. See [`LICENSE`](LICENSE).
