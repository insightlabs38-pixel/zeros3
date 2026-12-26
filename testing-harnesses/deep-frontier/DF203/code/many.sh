#!/bin/bash
# many.sh LAB_TEST BIN REAPER AWS N: N objects end by a rule while four workers PUT and GET elsewhere; the same probe alone
lab=$1 bin=$2 reaper=$3 aws=$4 n=$5
here=$(cd "$(dirname "$0")" && pwd); w=$(mktemp -d); port=9311; ep=http://127.0.0.1:$port
export AWS_ACCESS_KEY_ID=AKIATEST AWS_SECRET_ACCESS_KEY=secretsecret AWS_DEFAULT_REGION=us-east-1
for v in "" 1; do
  ZEROS3_DF203_OUT=$w/s$v ZEROS3_DF203_N=$n ZEROS3_DF203_VERSIONS=$v "$lab" -test.run TestDF203Many >/dev/null
  p=$(bash "$here/../../DF196/code/srv.sh" "$bin" "$w/s$v" $port)
  "$reaper" probe $ep 6000 | sed "s/^{/{\"versions\":\"$v\",\"beside\":\"nothing\",/"
  "$reaper" probe $ep 6000 >"$w/p" & sleep .3
  "$aws" --endpoint-url $ep s3api put-bucket-lifecycle-configuration --bucket set --lifecycle-configuration '{"Rules":[{"ID":"x","Status":"Enabled","Filter":{"Prefix":"logs/"},"Expiration":{"Date":"2020-01-01T00:00:00Z"}}]}'
  wait $!; sed "s/^{/{\"versions\":\"$v\",\"beside\":\"rules\",/" "$w/p"
  for i in $(seq 400); do grep -q 'lifecycle: ' "$w/s$v.log" && break; sleep .1; done
  grep -o 'lifecycle: .*' "$w/s$v.log"; ps -o rss= -p "$p"; kill "$p"; while kill -0 "$p" 2>/dev/null; do sleep .02; done
done
rm -rf "$w"
