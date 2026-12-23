#!/bin/bash
# offload_ab.sh PIN CAND STORE ROUNDS SCRATCH: `remote offload -apply` of a managed owner, interleaved A/A/B
PIN=$1 CAND=$2 STORE=$3 N=$4 W=$5; AK=AKIAZEROS3EXAMPLE01 SK=zeros3exampleSecretKeyForM1TestingOnly01
export ZEROS3_REMOTE_ACCESS_KEY_ID=$AK ZEROS3_REMOTE_SECRET_ACCESS_KEY=$SK
P=$(mktemp -d "$W/off.XXXX"); cp -a "$STORE" "$P/base"; "$PIN" tier move -store "$P/base" -from hot -to cold -all -apply >/dev/null || exit 1
i=0
for r in $(seq "$N"); do for arm in pinA pinB cand; do
  i=$((i+1)); T=$P/$i; mkdir "$T"; cp -a "$P/base" "$T/S"; port=$((9830+i)); B=$PIN; [ $arm = cand ] && B=$CAND
  "$PIN" serve -store "$T/R" -addr 127.0.0.1:$port -access-key $AK -secret-key $SK >/dev/null 2>&1 & srv=$!
  sleep 0.4; curl -s -o /dev/null --user $AK:$SK --aws-sigv4 aws:amz:us-east-1:s3 -X PUT http://127.0.0.1:$port/remote-packs
  "$PIN" remote init -store "$T/S" -endpoint http://127.0.0.1:$port -bucket remote-packs -prefix p >/dev/null
  "$PIN" remote manage -store "$T/S" -init -confirm-no-unmanaged-copies -apply >/dev/null
  t0=$(date +%s%N); "$B" remote offload -store "$T/S" -apply -json > "$T/out" 2>&1 || cat "$T/out"; t1=$(date +%s%N)
  python3 -I - "$arm" $(((t1-t0)/1000)) "$T/out" <<'PY'
import json,sys
o=json.load(open(sys.argv[3])); m=o.get("remote",{})
print(json.dumps({"arm":sys.argv[1],"ms":int(sys.argv[2])/1000,"objects":o.get("objects"),"packs":o.get("packs"),"bytes":o.get("object_bytes"),"gets":m.get("gets"),"heads":m.get("heads"),"puts":m.get("puts"),"get_bytes":m.get("bytes_down",m.get("get_bytes"))}))
PY
  kill $srv; wait $srv 2>/dev/null
done; done
