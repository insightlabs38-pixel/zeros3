#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; r="$PWD"
target="$r/ma3067/tmp/unstamped.go"
mkdir -p ma3067/tmp
state="$(python3 recovery-pack-audit/resume-maintenance.py "$r")"
for n in 3046 3049 3055 3057 3060 3063 3064;do
 if ! grep -q "^ma$n durable_reuse" <<<"$state";then echo "not certified: ma$n" >&2;exit 2;fi
done
bash ma3044/upstream-overlay.sh
owner="$r/ma3044/upstream/zeros3.go"
test "$(git hash-object "$owner")" = 5b26f4bbe9120694084db55cb7cb761681b8af66
t="$(mktemp -d ma3067/tmp/compose.XXXXXX)"
trap 'rm -rf -- "$t"' EXIT
cp "$owner" "$t/base.go"
patch --fuzz=0 --batch "$t/base.go" <ma3046/sealed-df94-independent-audit-portfolio.patch
test "$(git hash-object "$t/base.go")" = "$(cat ma3046/raw/engine.blob)"
cp "$t/base.go" "$t/combined.go"
for spec in "ma3049 sealed-df94-snapshot-single-open.patch" "ma3057 sealed-df94-same-dictionary-writer-reuse.patch" "ma3060 sealed-df94-forward-residual-bound.patch" "ma3063 sealed-df94-fused-envelope-reservation.patch" "ma3064 sealed-df94-dictionary-index-simplification.patch";do
 read -r stage patchfile <<<"$spec"
 cp "$owner" "$t/component.go"
 patch --fuzz=0 --batch "$t/component.go" <"$stage/$patchfile"
 test "$(git hash-object "$t/component.go")" = "$(cat "$stage/raw/engine.blob")"
 python3 ma3046/strip-generated.py "$owner" "$t/component.go" "$t/$stage.patch"
 patch --fuzz=0 --batch "$t/combined.go" <"$t/$stage.patch"
 printf 'exact component context %s\n' "$stage"
done
cp "$t/combined.go" "$t/inverse.go"
for stage in ma3064 ma3063 ma3060 ma3057 ma3049;do
 patch --fuzz=0 --batch -R "$t/inverse.go" <"$t/$stage.patch"
done
cmp "$t/inverse.go" "$t/base.go"
printf 'Exact semantic inverse to MA3046 %s\n' "$(git hash-object "$t/base.go")"
mv "$t/combined.go" "$target"
