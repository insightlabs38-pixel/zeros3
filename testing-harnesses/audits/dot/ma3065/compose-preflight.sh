#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; r="$PWD"
u=ma3044/upstream/zeros3.go
portfolio=ma3046/src/zeros3.go
test "$(git hash-object "$u")" = 5b26f4bbe9120694084db55cb7cb761681b8af66
test "$(git hash-object "$portfolio")" = "$(cat ma3046/raw/engine.blob)"
t="$(mktemp -d /tmp/zeros3-compose.XXXXXX)"
trap 'rm -rf -- "$t"' EXIT
cp "$portfolio" "$t/patch.go"
for spec in "ma3049 ma3049/src/zeros3.go certified" "ma3057 ma3057/src/zeros3.go certified" "ma3060 ma3060/src/zeros3.go certified" "ma3063 ma3063/tmp/check.go preview" "ma3064 ma3064/tmp/check.go preview";do
 read -r name source status <<<"$spec"
 if [[ "$status" == certified ]];then
  test "$(git hash-object "$source")" = "$(cat "$name/raw/engine.blob")"
  test "$(cat "$name/run.exit")" = 0
 fi
 cp "$source" "$t/$name.go"
 "$(dirname "$r")/toolchain/go/bin/gofmt" -w "$t/$name.go"
 python3 ma3046/strip-generated.py "$u" "$t/$name.go" "$t/$name.patch"
 patch --fuzz=0 --batch "$t/patch.go" <"$t/$name.patch" >/dev/null
 printf '%s %s: exact context\n' "$name" "$status"
done
for name in ma3064 ma3063 ma3060 ma3057 ma3049;do
 patch --fuzz=0 --batch -R "$t/patch.go" <"$t/$name.patch" >/dev/null
done
cmp "$t/patch.go" "$portfolio"
printf 'Composition inverse exact: %s\n' "$(git hash-object "$portfolio")"
