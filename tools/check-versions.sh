#!/usr/bin/env bash
# Report when stacks-core, stacks-signer or the API has a release newer than the versions pinned in
# sample.env (owner, 2026-12-03: the testnet seed skipped 4.1.0, the Epoch 4.1 hard fork, because the
# pins were behind).
#
#   tools/check-versions.sh     exit 1 when a newer release has its image published, 0 otherwise
#
# Read-only: release tags come from `git ls-remote`, images from `docker manifest inspect`; nothing
# here needs a token, writes to the repo, pushes or opens PRs. Bump the pins by hand (sample.env and
# the same defaults in compose.yaml, which CI checks match, then tools/sync-upstream-conf.sh <tag's
# commit> for the templates), test, commit, PR.
set -euo pipefail

REPO="$(cd -- "$(dirname "${0}")/.." >/dev/null 2>&1 ; pwd -P)"

pin() { sed -n "s/^${1}=//p" "${REPO}/sample.env" | tail -1; }

# CHECK_VERSIONS_FAKE (tests only, .github/ci/check-versions-test.sh): a directory with <name>.tags (what
# `git ls-remote --tags` would print) and published (one image:tag a line), instead of asking GitHub
# and the registries.
tags() { # name, repo url
	if [ -n "${CHECK_VERSIONS_FAKE:-}" ]; then
		cat "${CHECK_VERSIONS_FAKE}/${1}.tags"
	else
		git ls-remote --tags --refs "${2}"
	fi
}
published() { # image:tag
	if [ -n "${CHECK_VERSIONS_FAKE:-}" ]; then
		grep -qxF "${1}" "${CHECK_VERSIONS_FAKE}/published"
	else
		docker manifest inspect "${1}" >/dev/null 2>&1
	fi
}

# latest <name> <repo url> <tag pattern> <prefix to strip>: the newest release tag (no pre-releases)
latest() {
	tags "${1}" "${2}" | sed 's|.*refs/tags/||' | grep -E "${3}" | sed "s/^${4}//" | sort -V | tail -1
}

# newer a b: a is a later version than b
newer() { [ "${1}" != "${2}" ] && [ "$(printf '%s\n%s\n' "${1}" "${2}" | sort -V | tail -1)" = "${1}" ]; }

# A failed lookup must reach the check below (exit 2), not stop the script under set -e with exit 1, which
# means "newer releases are out" (owner, 2026-12-23: a timeout to GitHub did exactly that)
core_latest="$(latest core https://github.com/stacks-network/stacks-core '^[0-9]+(\.[0-9]+)+$' '')" || core_latest=""
api_latest="$(latest api https://github.com/hirosystems/stacks-blockchain-api '^v[0-9]+\.[0-9]+\.[0-9]+$' 'v')" || api_latest=""
if [ -z "${core_latest}" ] || [ -z "${api_latest}" ]; then
	echo "check-versions: couldn't read the release tags" >&2
	exit 2
fi

behind=0
check() { # name, pin variable, latest release, image (without tag)
	local name="${1}" pinned latest="${3}" image="${4}"
	pinned="$(pin "${2}")"
	if ! newer "${latest}" "${pinned}"; then
		printf 'ok      %-22s %s (latest %s)\n' "${name}" "${pinned}" "${latest}"
	elif published "${image}:${latest}"; then
		printf 'BEHIND  %-22s %s, latest %s: set %s=%s\n' "${name}" "${pinned}" "${latest}" "${2}" "${latest}"
		behind=1
	else
		printf 'note    %-22s %s, release %s tagged but %s:%s not published yet\n' "${name}" "${pinned}" "${latest}" "${image}" "${latest}"
	fi
}
check stacks-core STACKS_CORE_VERSION "${core_latest}" ghcr.io/stacks-network/stacks-core
check stacks-signer STACKS_SIGNER_VERSION "${core_latest}" ghcr.io/stacks-network/stacks-signer
check stacks-blockchain-api STACKS_BLOCKCHAIN_API_VERSION "${api_latest}" hirosystems/stacks-blockchain-api

if [ "${behind}" = 1 ]; then
	echo "Newer releases are out. Read their release notes (hard forks need the new version before activation),"
	echo "then bump sample.env and compose.yaml's defaults, sync the templates (tools/sync-upstream-conf.sh), test and open a PR."
	exit 1
fi
