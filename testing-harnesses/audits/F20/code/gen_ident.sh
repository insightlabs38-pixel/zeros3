#!/bin/sh
# Regenerate the rgPlanCacheProducers constant of a patched engine source in place (F20 research patch).
# usage: gen_ident.sh ENGINE_DIR [PCIDENT_BIN]
set -e
D=$1; P=${2:-/home/user/f20/bin/pcident}
dig=$("$P" "$D/zeros3.go" | python3 -I -c 'import json,sys; print(json.load(sys.stdin)["union"]["digest"])')
sed -i "s/^const rgPlanCacheProducers = \".*\"$/const rgPlanCacheProducers = \"$dig\"/" "$D/zeros3.go"
grep -c "^const rgPlanCacheProducers = \"$dig\"$" "$D/zeros3.go" >/dev/null
echo "$dig"
