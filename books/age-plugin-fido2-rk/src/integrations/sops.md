<!-- SPDX-License-Identifier: CC0-1.0
  -- SPDX-FileContributor: Jaxxen & age-plugin-fido2-rk contributors
  -->

# sops

sops embeds age as a library and, since 3.10, runs age plugins found on `PATH`,
using age's terminal interface for their prompts. It has no `-j` flag: it takes
identities from `SOPS_AGE_KEY_FILE`, `SOPS_AGE_KEY` or `SOPS_AGE_KEY_CMD`.

<!-- provenance pending -->

**RK-integ-5a53b3** — The plugin supports sops 3.10 or later, used with the
empty identity:

```
export SOPS_AGE_KEY=AGE-PLUGIN-FIDO2-RK-1PE25CT
```

The identity is a constant — the same for every user and key, and not secret —
so it can live in a shell profile or be committed. Nothing per-device has to be
stored, which keeps the "no identity file" goal intact for sops.

Spike [`sops-pin`](../reference/spikes.md#sops-pin) found sops 3.13.3 passing
the plugin's PIN prompt and confirmations through to the terminal. It shows none
of the plugin's messages, not even with `--verbose`, so under sops nothing says
"touch your key".

**RK-integ-f41d8f** — The README states that sops shows none of the plugin's
messages: under sops the PIN prompt is what names the touch, and a touch-only
credential's request shows only as the key blinking.

**RK-integ-b8db5d** — With other identities in the same variable, the README
recommends listing native age keys before the plugin's identity, so files those
keys can open never reach the plugin's prompts.

## Costs the README states

<!-- provenance pending -->

**RK-integ-b02a4f** — sops starts one plugin process per encrypted blob, and
stanzas do not say which credential they are for. So a blob for a different
`fido2-rk` credential costs a prompt and a touch before it is rejected. The
README states this, and recommends listing the everyday key's recipient first in
`.sops.yaml`.

With two security keys in one `.sops.yaml` — the recommended backup setup — a
decryption with only the backup key plugged in prompts twice. The alternative, a
credential hint in each stanza, would make files linkable, so the cost is
accepted (see [Accepted costs](../roadmap/accepted-costs.md)).

**RK-integ-2abb01** — sops wraps the data key separately for each recipient, so
age's `postquantum` label check never spans the keys of a `.sops.yaml`. The
README states that a post-quantum recipient next to classic ones protects a file
only as well as the weakest of them.

Spike [`sops-pin`](../reference/spikes.md#sops-pin) found sops 3.13.3 wrapping
the data key separately for each recipient, which this statement relies on.

**RK-integ-2b86eb** — Encrypting with sops to a plugin recipient needs the
plugin on `PATH` wherever sops wraps a data key: `sops encrypt`, `sops
updatekeys`, and `sops edit` creating a new file. Native recipients remove that need for encryptors who cannot
install the plugin.

## Symmetric recipients

{{#option O-ea5867}}

<!-- provenance pending -->

**RK-integ-f434de** — A [symmetric recipient](../format/symmetric.md) works in
`.sops.yaml` only for people who hold its key: `sops encrypt`, every `sops
updatekeys`, and `sops edit` creating a new file ask for a touch and, for a UV
credential, user verification. Saving an existing file in `sops edit` does not,
because sops keeps its data key. The README states this, and that
nobody else (a colleague, CI) can encrypt to it.

## Tests

<!-- provenance pending -->

**RK-integ-82a015** — The mock end-to-end tests run real `sops` for encrypt,
decrypt and `sops edit` with `SOPS_AGE_KEY` set to the empty identity.
