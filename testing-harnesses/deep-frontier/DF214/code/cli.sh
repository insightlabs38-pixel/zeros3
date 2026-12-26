#!/bin/bash
# cli.sh ZEROS3 WORK: the commands, on a running and on a stopped store, killed in the middle of a fetch and of a publication. Needs python3 with pyarrow and duckdb.
set -eu
Z=$1; W=$2; export AWS_ACCESS_KEY_ID=ak AWS_SECRET_ACCESS_KEY=secretkey
rm -rf "$W"; mkdir -p "$W"; cd "$W"
trap 'kill $P 2>/dev/null || true' EXIT
start() { $Z serve -store s -addr 127.0.0.1:19390 -access-key ak -secret-key secretkey >>log 2>&1 & P=$!; until curl -s -o /dev/null http://127.0.0.1:19390/; do sleep .05; done; }
start; E="-endpoint http://127.0.0.1:19390"; S="curl -sSf --aws-sigv4 aws:amz:us-east-1:s3 --user ak:secretkey"
$S -X PUT http://127.0.0.1:19390/lake
python3 - <<'P'
import pyarrow as pa, pyarrow.parquet as pq, os, random
random.seed(1)
for v in (1, 2):
    for i in range(60):
        if v == 2 and i % 7 == 0: continue
        d = f"v{v}/day={i // 10}"; os.makedirs(d, exist_ok=True); n = i if v == 1 or i % 5 else i + 1000
        pq.write_table(pa.table({"n": range(n, n + 20000), "s": [str(random.Random(n + j).random()) for j in range(20000)]}), f"{d}/{i}.parquet")
P
put() { $Z sync $E "$1" s3://lake/x >/dev/null; }  # a directory; "=" in names, which curl signs wrong
put v1; ID=$($Z capture create $E -name x data=s3://lake/x | sed -n 's/.*"series": "\(.*\)".*/\1/p')
(cd v1; find . -type f | sort) >a; (cd v2; find . -type f | sort) >b
comm -23 a b | sed 's#^\./##' | while read f; do $S -X DELETE "http://127.0.0.1:19390/lake/x/$(echo "$f" | sed s/=/%3D/g)"; done
put v2; $Z capture take $E $ID >/dev/null
$Z dataset changes $E -since 1 $ID >feed; tail -1 feed | grep -q '"end":true' && echo "ok   feed, $(wc -l <feed) lines"
for i in 20 25 30 35 40 45 50; do ls -d all* >/dev/null 2>&1 && break; timeout -s KILL 0.0$i $Z dataset fetch $E -since none -out all $ID >/dev/null 2>&1 || true; done 2>/dev/null; ls -d all.fetching-* >/dev/null && echo "ok   cut fetches leave their work"
$Z dataset fetch $E -since none -out all $ID >r; diff -r v2 all/files && echo "ok   the version, $(grep fetched_bytes r | tr -d ' ,') of $(grep '"bytes"' r | head -1 | tr -d ' ,')"; ! ls -d all.fetching-* 2>/dev/null
$Z dataset fetch $E -since 1 -out new $ID >/dev/null; rm -rf m; cp -r v1 m; comm -23 a b | (cd m; xargs rm); cp -r new/files/. m/; diff -r v2 m && echo "ok   the changes, applied"
count() { python3 -c "
import duckdb, sys; c = duckdb.connect(); c.execute('load iceberg; load httpfs'); c.execute(\"create secret (type s3, key_id 'ak', secret 'secretkey', endpoint '127.0.0.1:19390', url_style 'path', use_ssl false, region 'us-east-1')\")
print(c.execute(\"select count(*), sum(n)::bigint, count(distinct day) from iceberg_scan('s3://tables/x')\").fetchone() == duckdb.execute(\"select count(*), sum(n)::bigint, count(distinct day) from read_parquet('$1/**/*.parquet')\").fetchone())"; }
$Z dataset publish $E -plan $ID s3://tables/x >plan; $Z dataset publish $E -partition day:int $ID@1 s3://tables/x >/dev/null; [ "$(count v1)" = True ] && echo "ok   DuckDB, version 1"
($Z dataset publish $E $ID s3://tables/x >/dev/null 2>&1 &) ; sleep 0.0$((RANDOM % 3)); kill -9 $P; wait $P 2>/dev/null || true
$Z dataset publish -store s $ID s3://tables/x | grep -q '"capture": ".*@2"' && echo "ok   killed, then published on the stopped store"
$Z dataset changes -store s -since 1 $ID | cmp - feed && echo "ok   the same feed from the stopped store"; $Z dataset fetch -store s -since 1 -out off $ID >/dev/null; diff -r new off && echo "ok   the same files"
start; [ "$(count v2)" = True ] && echo "ok   DuckDB, version 2"
no() { if "$@" >/dev/null 2>e; then echo "FAIL $*"; exit 1; else echo "no   $(head -c 170 e)"; fi; }
no $Z dataset changes $E $ID; no $Z dataset changes $E -since 9 $ID; no $Z dataset fetch $E -since 1 -out new $ID; no $Z dataset publish $E $ID s3://lake/x/t; no $Z dataset publish $E -partition day:int $ID s3://tables/x; no $Z dataset changes $E -since 1 -where zone=1 $ID
$Z capture prune $E -keep 1 $ID >/dev/null; no $Z dataset changes $E -since 1 $ID
kill $P; wait $P 2>/dev/null || true; $Z verify -store s >/dev/null && echo "ok   verify"
