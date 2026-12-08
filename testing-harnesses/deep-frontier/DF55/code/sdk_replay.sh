#!/usr/bin/env bash
# usage: ZBIN W BIN LIB PORT PY sdk_replay.sh
set -u; . "$LIB"; rm -rf "$W/store"; : >"$W/serve.log"
start_serve "$W/store" || exit 2
c24 mkbucket -b vb >/dev/null; c24 mkbucket -b eb >/dev/null
printf 'one-%.0s' $(seq 50) >"$W/v1"; printf 'two-%.0s' $(seq 60) >"$W/v2"
for k in k1 k2 k3 k4; do c24 raw -m PUT -p /vb/$k -body "$W/v1" >/dev/null; c24 raw -m PUT -p /vb/$k -body "$W/v2" >/dev/null; done
HIST=$("$ZBIN" versions -store "$W/store" -bucket vb -key k1 -json 2>/dev/null | python3 -c 'import json,sys; d=json.load(sys.stdin); v=d if isinstance(d,list) else d.get("versions",d.get("Versions",[])); print([x for x in v if not x.get("current",x.get("Current",False))][0].get("version_id") or [x for x in v][0].get("VersionID"))' 2>/dev/null)
echo "historical version id: $HIST"
"$PY" "$(dirname "$0")/sdk_replay.py" "$EP" "$AK" "$SK" "${HIST:-unknown}"
stop_serve
