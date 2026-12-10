#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
pin=097a411a83bf7e7a323ddc16d3c9f05e929b0b40
mkdir -p df6566/pristine
sourceat="https://raw.githubusercontent.com/insightlabs38-pixel/zeros3/$pin"
for f in zeros3.go go.mod;do
 if [ ! -s "df6566/pristine/$f" ];then
  curl -fLsS --connect-timeout 12 --max-time 45 "$sourceat/$f" -o "df6566/pristine/$f.pending"
  mv "df6566/pristine/$f.pending" "df6566/pristine/$f"
 fi
done
test "$(git hash-object df6566/pristine/zeros3.go)" = ad201b7b62de76304dc5e85d80a3d9c9cb400a08
test "$(git hash-object df6566/pristine/go.mod)" = 09e4dd65a72eddfb3bb72c77194adda5226883e4
while read -r sha f;do
 if [ ! -e "df6566/pristine/$f" ];then
  curl -fLsS --connect-timeout 12 --max-time 45 "$sourceat/$f" -o "df6566/pristine/$f.pending"
  mv "df6566/pristine/$f.pending" "df6566/pristine/$f"
 fi
 test "$(git hash-object "df6566/pristine/$f")" = "$sha"
 printf '%s  %s\n' "$sha" "$f"
done >ma981/raw/changed-root-test-blobs.txt <<'PINS'
60122a9b5df2f4f1904b6f9c3a338bceaeb78433 zeros3_df57_diff_test.go
17aa146ddd1505ad6a54df6d25a886d5f9df0b53 zeros3_df65_bench_test.go
c999b754b6a0609c71b79750917361f0e619723f zeros3_df66_bench_test.go
PINS
sha256sum df6566/pristine/* >ma981/raw/df65-df66-input-pins.txt
