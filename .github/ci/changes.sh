#!/usr/bin/env bash
# shellcheck disable=SC2034 # the flags are read through ${!k} at the end
# Which kinds of checks a pull request needs, from the files it changes (owner, 2026-12-23: a docs edit
# shouldn't wait on the boots). Prints, and with GITHUB_OUTPUT writes, one flag per kind:
#   stack  the stack itself: compose.yaml, sample.env (the image pins), conf/, scripts/, the config and
#          seed jobs: the compose matrix, rules, lint, check-config and the boots
#   seed   the seed job's code: its image build and tests
#   sbd    sbd's code: its tests
#   docs   Markdown: the link check, the settings-documented rule and sbd's "plans documented" test
# Anything else, a change to CI itself, a run that isn't a pull request (a push, by hand), or no base
# to compare with turns on every flag: when unsure, everything runs.
#
#   .github/ci/changes.sh [base]    base: the commit to compare HEAD with (the PR's base)
set -euo pipefail

base="${1:-}"
stack=false seed=false sbd=false docs=false all=false

if [ -z "${base}" ] || ! files="$(git diff --name-only "${base}...HEAD" 2>/dev/null)"; then
	all=true
else
	while IFS= read -r f; do
		[ -n "${f}" ] || continue
		case "${f}" in
			.github/*) all=true ;;
			*.md | docs/*) docs=true ;;
			tools/sbd/*) sbd=true ;;
			tools/seed/*) seed=true stack=true ;;
			compose.yaml | sample.env | conf/* | scripts/* | tools/config/* | tools/monitoring/* | tools/*.sh | \
				.dclintrc.yaml | .yamllint.yaml | .hadolint.yaml) stack=true ;;
			.gitignore | LICENSE) ;;
			*) all=true ;;
		esac
	done <<<"${files}"
fi
if ${all}; then
	stack=true seed=true sbd=true docs=true
fi

for k in stack seed sbd docs; do
	echo "${k}=${!k}"
	if [ -n "${GITHUB_OUTPUT:-}" ]; then
		echo "${k}=${!k}" >> "${GITHUB_OUTPUT}"
	fi
done
