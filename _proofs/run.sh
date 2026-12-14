#!/usr/bin/env bash
# Runs every proof check under _proofs, or those under the given directories.
# The go tool skips directories starting with "_" in ./... patterns, so each
# proof package is passed explicitly.
set -uo pipefail

cd "$(dirname "$0")/.."

roots=("${@:-_proofs}")
race=()
if command -v gcc >/dev/null 2>&1; then
	export CGO_ENABLED=1
	race=(-race)
fi

status=0
while IFS= read -r dir; do
	if go test "${race[@]}" "./${dir}" >/tmp/proof.$$ 2>&1; then
		printf 'PASS  %s\n' "${dir}"
	else
		printf 'FAIL  %s\n' "${dir}"
		sed 's/^/      /' /tmp/proof.$$ | head -20
		status=1
	fi
done < <(find "${roots[@]}" -name '*_test.go' -not -path '*/internal/*' -exec dirname {} \; | sort -u)

rm -f /tmp/proof.$$
exit "${status}"
