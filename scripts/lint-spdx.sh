#!/usr/bin/env bash
# SPDX-License-Identifier: CC0-1.0
# SPDX-FileContributor: Jaxxen & NixIPI Spec contributors

# Every file opens with the CC0 notice: an SPDX-License-Identifier of CC0-1.0
# and an SPDX-FileContributor line naming Jaxxen and a project's contributors.
# The license text, the flake lock and generated JSON carry none.

set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/.."

if git rev-parse --git-dir >/dev/null 2>&1; then
    mapfile -t files < <(git ls-files)
else
    mapfile -t files < <(find . \( -path ./.git -o -path ./public -o -path './result*' \
        -o -path './books/*/book' -o -name .direnv -o -path ./.claude/settings.local.json \) \
        -prune -o -type f -printf '%P\n' | sort)
fi

failures=0
for file in "${files[@]}"; do
    case "$file" in
        LICENSE | LICENSES/* | flake.lock | *.json) continue ;;
    esac
    head="$(head -n 5 "$file")"
    if ! grep -q 'SPDX-License-Identifier: CC0-1.0' <<< "$head" ||
        ! grep -q 'SPDX-FileContributor: Jaxxen & .* contributors' <<< "$head"; then
        echo "spdx: $file lacks the CC0 notice" >&2
        failures=$((failures + 1))
    fi
done

if [ "$failures" -gt 0 ]; then
    echo "$failures file(s) without the CC0 notice" >&2
    exit 1
fi
echo "spdx: ok (${#files[@]} file(s))"
