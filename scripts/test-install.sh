#!/bin/bash
# Installs the files that build-archives.sh left in dist with install.sh, in a temporary folder.
#
#   ./scripts/test-install.sh 1.0.1
set -euo pipefail
cd "$(dirname "$0")/.."
version=$1
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
published="$work/releases/download/v$version"
mkdir -p "$published" "$work/home"
cp dist/Jaywalk-"$version"-*.tar.gz "$published/"

ok() { echo "ok  $1"; }
failed() { echo "FAILED: $1" >&2; cat "$work/log" >&2; exit 1; }
publish() { (cd "$published" && if command -v sha256sum >/dev/null; then sha256sum -- *.tar.gz; else shasum -a 256 -- *.tar.gz; fi > install-sh.sha256); }
# The same way a person runs it: sh reads the script from a pipe.
run() { env HOME="$work/home" JAYWALK_RELEASES="file://$work/releases" JAYWALK_VERSION="$version" "$@" sh < scripts/install.sh > "$work/log" 2>&1; }
program="$work/home/.local/bin/jaywalk"

publish
run || failed 'installs'
[[ $("$program" version) == *"$version"* ]] || failed "the program says it is $version"
ok "installs $version"
grep -q 'is not in the PATH' "$work/log" || failed 'says that the folder is not in the PATH'
grep -q 'jaywalk pair' "$work/log" || failed 'says what to do next'
ok 'says what to do next'

run PATH="$work/home/.local/bin:$PATH" || failed 'updates'
grep -q 'start it again' "$work/log" || failed 'says that it was an update'
! grep -q 'is not in the PATH' "$work/log" || failed 'finds the folder in the PATH'
ok 'updates'

run JAYWALK_FOLDER="$work/other place" || failed 'installs in another folder'
[ -x "$work/other place/jaywalk" ] || failed 'the program is in the other folder'
ok 'installs in another folder'

rm "$program"
for file in "$published"/*.tar.gz; do echo changed >> "$file"; done
! run || failed 'refuses a changed file'
grep -q 'its hash is not the published one' "$work/log" || failed 'says that the file was changed'
[ ! -e "$program" ] || failed 'installs nothing when the file was changed'
ok 'refuses a changed file'

! run JAYWALK_VERSION=99.0.0 || failed 'refuses a version that does not exist'
grep -q 'version 99.0.0 has no file' "$work/log" || failed 'says that the version does not exist'
ok 'refuses a version that does not exist'

head -c "$(($(wc -c < scripts/install.sh) / 2))" scripts/install.sh > "$work/half.sh"
publish
env HOME="$work/home" JAYWALK_RELEASES="file://$work/releases" JAYWALK_VERSION="$version" sh < "$work/half.sh" > "$work/log" 2>&1 || true
[ ! -e "$program" ] || failed 'a script cut in half installs nothing'
ok 'a script cut in half installs nothing'
