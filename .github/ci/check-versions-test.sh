#!/usr/bin/env bash
# Synthetic test of tools/check-versions.sh: made-up release tags and published images
# (CHECK_VERSIONS_FAKE), no network. Each scenario's exit code and output are checked.
set -euo pipefail

REPO="$(cd -- "$(dirname "${0}")/../.." >/dev/null 2>&1 ; pwd -P)"
TMP="$(mktemp -d)"
trap 'rm -rf "${TMP}"' EXIT
pin() { sed -n "s/^${1}=//p" "${REPO}/sample.env" | tail -1; }
CORE="$(pin STACKS_CORE_VERSION)" API="$(pin STACKS_BLOCKCHAIN_API_VERSION)"

fail=0
# scenario <name> <want exit> <want in output> <core tags> <api tags> <published images...>
scenario() {
	local name="${1}" want="${2}" grepfor="${3}" core="${4}" api="${5}"; shift 5
	local dir="${TMP}/${name// /_}"
	mkdir -p "${dir}"
	[ "${core}" = "-" ] || for t in ${core}; do printf 'abc\trefs/tags/%s\n' "${t}"; done > "${dir}/core.tags"
	[ "${api}" = "-" ] || for t in ${api}; do printf 'abc\trefs/tags/%s\n' "${t}"; done > "${dir}/api.tags"
	printf '%s\n' "$@" > "${dir}/published"
	local out code=0
	out="$(CHECK_VERSIONS_FAKE="${dir}" "${REPO}/tools/check-versions.sh" 2>&1)" || code=$?
	if [ "${code}" = "${want}" ] && grep -qF -- "${grepfor}" <<<"${out}"; then
		echo "ok   ${name}"
	else
		echo "FAIL ${name}: exit ${code} (want ${want}), want \"${grepfor}\" in:"
		sed 's/^/     /' <<<"${out}"
		fail=1
	fi
}

scenario "current" 0 "ok      stacks-core            ${CORE} (latest ${CORE})" "${CORE}" "v${API}"
scenario "newer and published" 1 "BEHIND  stacks-core            ${CORE}, latest 99.0.0: set STACKS_CORE_VERSION=99.0.0" \
	"${CORE} 99.0.0" "v${API}" ghcr.io/stacks-network/stacks-core:99.0.0 ghcr.io/stacks-network/stacks-signer:99.0.0
scenario "newer, image not published yet" 0 "release 99.0.0 tagged but ghcr.io/stacks-network/stacks-core:99.0.0 not published yet" \
	"${CORE} 99.0.0" "v${API}"
scenario "pre-releases ignored" 0 "ok      stacks-blockchain-api  ${API} (latest ${API})" \
	"${CORE} 99.0.0-rc1" "v${API} v99.0.0-beta.1"
scenario "a tag lookup fails" 2 "couldn't read the release tags" "${CORE}" -

[ "${fail}" = 0 ] && echo "check-versions: all scenarios pass"
exit "${fail}"
