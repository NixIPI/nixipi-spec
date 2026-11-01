<!-- SPDX-License-Identifier: CC0-1.0
  -- SPDX-FileContributor: Jaxxen & age-plugin-fido2-rk contributors
  -->

# No persistence

{{#quote Q-6da8d6}}

<!-- provenance pending -->

**RK-host-25c51d** — The plugin creates, writes, renames or deletes no file,
unless the user passes `-o`/`--output PATH`.

**RK-host-ff289e** — The output file receives only public data: recipients,
identities, labels and fingerprints. It is opened with
`O_CREAT|O_EXCL|O_WRONLY|O_CLOEXEC` and mode `0644` (subject to the umask). An
existing file is refused unless `--force` is given, in which case it is opened
with `O_TRUNC` instead of `O_EXCL`.

**RK-host-e63f7a** — The plugin keeps no logs, caches, state, temporary files or
lock files. Diagnostic output goes to standard error only.

**RK-host-b341bc** — Standard output and standard error carry only non-secret
data: recipients, identities, labels, credential-ID prefixes, fingerprints,
prompts and messages.

The private key of a resident credential never leaves the authenticator; not
even the plugin sees it. In plugin mode standard output is age's protocol pipe,
which by design carries the unwrapped file key back to age. That is a pipe to
the parent process, never a file.

**RK-host-a083f7** — Nothing secret is ever placed in the plugin's command line
or environment.

These invariants are enforced by the kernel as well as by the code (see [Process
hardening](process-hardening.md)), and tested with a canary run (see
[Testing](../engineering/testing.md)).
