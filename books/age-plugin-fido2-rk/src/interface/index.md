<!-- SPDX-License-Identifier: CC0-1.0
  -- SPDX-FileContributor: Jaxxen & age-plugin-fido2-rk contributors
  -->

# Interface

What a user types and sees. The binary is `age-plugin-fido2-rk`; it runs in one
of two modes.

- **Plugin mode**, when age (or rage, or sops) starts it with `--age-plugin=…`.
  It speaks the age plugin protocol and nothing else on standard output.
- **Command mode**, when a user runs it with a subcommand.

- [Commands](commands.md) — every subcommand and flag.
- [Plugin mode](plugin-mode.md) — the age plugin protocol side.
- [Messages and errors](messages.md) — wording and style rules.
- [Environment](environment.md) — every environment variable, exit codes,
  debugging.
- [Transcripts](transcripts.md) — the normative text of each interaction.
