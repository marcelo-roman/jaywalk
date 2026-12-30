#!/bin/bash
# Shows how many times each file of each release was downloaded, from the public counters of GitHub. Needs gh.
# Each install script downloads its own list of hashes, so those two files count the installs with a command.
set -euo pipefail
# shellcheck disable=SC2016 # $version belongs to jq
gh api --paginate repos/marcelo-roman/jaywalk/releases --jq '.[] | .tag_name as $version | .assets[] | [$version, .download_count, .name] | @tsv' |
	awk -F '\t' '
		$3 == "install-sh.sha256" { sh += $2; $3 = "curl | sh (macOS and Linux)" }
		$3 == "install-ps1.sha256" { ps1 += $2; $3 = "irm | iex (Windows)" }
		{ printf "%-10s %7d  %s\n", $1, $2, $3 }
		END { printf "\nWith a command: %d on macOS and Linux, %d on Windows\n", sh, ps1 }'
