#!/bin/bash
# Unpacks what `make release` packed and proves that it is the release: it holds one
# thing, which says its number and its commit, and on macOS its signature holds.
#
#   packaging/check-release.sh 1.2.3 <commit>
set -euo pipefail

number=$1 commit=$2
packed=(bin/release/booster-*.tar.gz)
[ ${#packed[@]} = 1 ] || { echo "not one packed file: ${packed[*]}"; exit 1; }
out=$(mktemp -d)
trap 'rm -rf "$out"' EXIT
tar -C "$out" -xzf "${packed[0]}"

case "$(ls -A "$out")" in
booster) program=$out/booster ;;
booster.app)
	program=$out/booster.app/Contents/MacOS/booster
	codesign --verify --strict "$out/booster.app"
	;;
*) echo "${packed[0]} holds: $(ls -A "$out")"; exit 1 ;;
esac

said=$("$program" version)
want="booster $number of commit ${commit:0:12}"
[ "$said" = "$want" ] || { echo "it says \"$said\", not \"$want\""; exit 1; }
echo "${packed[0]}: $said, $(du -h "${packed[0]}" | cut -f1)"
