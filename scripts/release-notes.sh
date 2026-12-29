#!/bin/bash
# Prints the section of a version in the changelog. A pre-release uses the ones of its final version, or what is unreleased.
set -euo pipefail
cd "$(dirname "$0")/.."
version=$1

section() { awk -v title="## [$1]" 'index($0, title) == 1 { on = 1; next } /^## \[|^\[.*\]: / { on = 0 } on' CHANGELOG.md | sed '/./,$!d'; }

notes=$(section "$version")
if [ -z "$notes" ] && [[ $version == *-* ]]; then notes=$(section "${version%%-*}"); fi
if [ -z "$notes" ] && [[ $version == *-* ]]; then notes=$(section Unreleased); fi
[ -n "$notes" ] || { echo "CHANGELOG.md has no notes for $version" >&2; exit 1; }
printf '%s\n' "$notes"
