/* SPDX-License-Identifier: CC0-1.0
 * SPDX-FileContributor: Jaxxen & NixIPI Spec contributors
 */

{
  description = "NixIPI Spec: the specifications NixIPI's programs are built from";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
    acta = {
      url = "gitlab:nixipi/acta";
      inputs.nixpkgs.follows = "nixpkgs";
    };
  };

  outputs = { self, nixpkgs, acta }:
    let
      lib = nixpkgs.lib;
      systems = [ "x86_64-linux" "aarch64-linux" ];
      forAllSystems = f: lib.genAttrs systems (system: f nixpkgs.legacyPackages.${system});
      actaFor = pkgs: acta.packages.${pkgs.stdenv.hostPlatform.system}.acta;
      books = [ "acta" "nihil" "age-plugin-fido2-rk" ];
      tree = lib.fileset.toSource {
        root = ./.;
        fileset = lib.fileset.unions [ ./acta.kdl ./books ./corpus ];
      };
    in
    {
      packages = forAllSystems (pkgs:
        lib.genAttrs books
          (book: acta.lib.mkBook {
            inherit pkgs book;
            pname = "${book}-book";
            src = tree;
          })
        // rec {
          site = (acta.lib.mkSite {
            inherit pkgs;
            pname = "nixipi-spec-site";
            src = tree;
          }).overrideAttrs {
            postInstall = ''
              fonts=("$out"/${lib.head books}/fonts/fonts-*.css)
              [ -f "''${fonts[0]}" ] || {
                echo "no font stylesheet in the book ${lib.head books}" >&2
                exit 1
              }
              cp ${./site/index.html} "$out/index.html"
              substituteInPlace "$out/index.html" --replace-fail @fonts@ "''${fonts[0]#"$out"/}"
              for book in ${lib.escapeShellArgs books}; do
                grep -q "href=\"$book/\"" "$out/index.html" || {
                  echo "site/index.html does not link the book $book" >&2
                  exit 1
                }
              done
            '';
          };
          default = site;
        });

      apps = forAllSystems (pkgs:
        let
          serve = pkgs.writeShellScriptBin "nixipi-spec-serve" ''
            set -euo pipefail
            if [ ! -f acta.kdl ]; then
              echo "nixipi-spec-serve: run this from the repository root" >&2
              exit 1
            fi
            book="''${1:?usage: nixipi-spec-serve <book>}"
            shift
            export PATH="${lib.makeBinPath [ pkgs.mdbook (actaFor pkgs) ]}:$PATH"
            exec mdbook serve "books/$book" "$@"
          '';
          site = pkgs.writeShellScriptBin "nixipi-spec-site" ''
            exec ${pkgs.darkhttpd}/bin/darkhttpd ${self.packages.${pkgs.stdenv.hostPlatform.system}.site} --addr 127.0.0.1 --port 3000 "$@"
          '';
        in
        {
          default = {
            type = "app";
            program = "${site}/bin/nixipi-spec-site";
            meta.description = "Serve every book, built, on 127.0.0.1:3000";
          };
          serve = {
            type = "app";
            program = "${serve}/bin/nixipi-spec-serve";
            meta.description = "Serve one book with live reload";
          };
        });

      devShells = forAllSystems (pkgs: {
        default = pkgs.mkShell {
          packages = [ (actaFor pkgs) ] ++ (with pkgs; [
            mdbook
            nixpkgs-fmt
            shellcheck
            ripgrep
            yq-go
          ]);
        };
      });

      checks = forAllSystems (pkgs:
        lib.genAttrs books (book: self.packages.${pkgs.stdenv.hostPlatform.system}.${book})
        // {
          acta = pkgs.runCommand "nixipi-spec-acta" { nativeBuildInputs = [ (actaFor pkgs) ]; } ''
            acta check --root ${tree}
            touch "$out"
          '';

          spdx = pkgs.runCommand "nixipi-spec-spdx"
            { nativeBuildInputs = with pkgs; [ bash coreutils findutils gnugrep ]; } ''
            cp -r ${lib.cleanSource ./.} src
            chmod -R +w src
            cd src
            bash scripts/lint-spdx.sh
            touch "$out"
          '';

          shell = pkgs.runCommand "nixipi-spec-shellcheck" { nativeBuildInputs = [ pkgs.shellcheck ]; } ''
            shellcheck ${./ci.sh} ${./scripts}/*.sh
            touch "$out"
          '';
        });

      formatter = forAllSystems (pkgs: pkgs.nixpkgs-fmt);
    };
}
