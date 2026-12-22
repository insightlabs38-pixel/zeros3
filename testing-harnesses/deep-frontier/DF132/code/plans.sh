#!/bin/bash
# plans.sh BIN PROFILE "FLAGS" STORES...: dry plans, 2 at a time
b=$1 p=$2 fl=$3; shift 3
printf '%s\n' "$@" | xargs -P${P:-2} -I{} bash -c 'o=$(ZEROS3_PLAN_CACHE=off '$S'/bin/zeros3-'$b' authority optimize -store '$S'/st/{} -profile '$p' '"$fl"' 2>/dev/null); echo "$o" | python3 -c "
import json,sys
j=json.load(sys.stdin); c,q=j[\"cdc_only\"],j[\"planned\"]
print(\"%-15s %-8s %-28s cdc %9d plan %9d (%.3f) %3s delta %3s cdc d%s | cand %5.1fs srch %5.1fs sparse %5.0f whole %6.0f\"%(\"{}\",\"'$p'\",\"'"$fl"'\",c[\"bytes\"],q[\"bytes\"],q[\"bytes\"]/c[\"bytes\"],q.get(\"deltas\"),q.get(\"cdc\"),q.get(\"max_depth\"),j[\"candidate_seconds\"],j[\"search_seconds\"],q[\"sparse_us\"],q[\"whole_us\"]))"'
