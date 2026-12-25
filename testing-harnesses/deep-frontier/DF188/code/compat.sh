#!/usr/bin/env bash
# compat.sh PIN CANDIDATE: real processes and the command line. The pin's build beside this one on the same stores.
set -uo pipefail
pin=$1 new=$2 d=$(mktemp -d) port=19188
export AWS_ACCESS_KEY_ID=lab AWS_SECRET_ACCESS_KEY=labsecretkey
ep=http://127.0.0.1:$port
up() { "$1" serve -store "$d/s" -addr 127.0.0.1:$port -access-key lab -secret-key labsecretkey >"$d/log" 2>&1 & pid=$!; for _ in $(seq 100); do "$new" probe -endpoint $ep >/dev/null 2>&1 && return; sleep .05; done; return 1; }
down() { kill -INT $pid; wait $pid 2>/dev/null; }
say() { printf '%-86s %s\n' "$1" "$2"; }
mkdir -p "$d/f/sub"; for i in 1 2 3 4 5; do echo "file $i" >"$d/f/sub/$i"; done
up "$pin"; curl -s -o /dev/null --aws-sigv4 aws:amz:us-east-1:s3 -u lab:labsecretkey -X PUT $ep/b
"$new" sync -endpoint $ep "$d/f" s3://b/tmp >/dev/null
"$new" rename -endpoint $ep s3://b/tmp/ s3://b/x/ >"$d/o" 2>&1; say "rename against the pin's server: exit $?" "$(tail -1 "$d/o")"
down
up "$new"
"$new" rename -endpoint $ep s3://b/tmp/ s3://b/final/ >"$d/o" 2>&1; say "rename of the pin's objects: exit $?" "$(tr -d ' \n' <"$d/o")"
"$new" rename -endpoint $ep s3://b/final/sub/1 s3://b/final/sub/2 >"$d/o" 2>&1; say "rename onto an object: exit $?" "$(tail -1 "$d/o" | cut -c1-90)"
echo '{"if":[{"object":"s3://b/final/sub/1","exists":true}],"do":[{"put":"s3://b/NOW","text":"final"},{"delete_prefix":"s3://b/final/sub/2"}]}' >"$d/q"
id=$("$new" operation new)
"$new" transaction -endpoint $ep -dry-run "$d/q" >"$d/o" 2>&1; say "dry run: exit $?" "$(tr -d ' \n' <"$d/o")"
"$new" transaction -endpoint $ep -operation-id $id "$d/q" >"$d/o" 2>&1; say "transaction: exit $?" "$(tr -d ' \n' <"$d/o" | grep -o '"operation":.*')"
kill -9 $pid; wait $pid 2>/dev/null; up "$new"
"$new" transaction -endpoint $ep -operation-id $id "$d/q" >"$d/o" 2>&1; say "again after SIGKILL and restart: exit $?" "$(tr -d ' \n' <"$d/o" | grep -o '"operation":.*')"
down
"$pin" stats -store "$d/s" >"$d/o" 2>&1; say "the pin's build on the store: exit $?" "$(tail -1 "$d/o" | cut -c1-120)"
"$new" verify -store "$d/s" -deep >"$d/o" 2>&1; say "verify -deep: exit $?" ""
"$new" journal seal -fold -store "$d/s" >"$d/o" 2>&1; say "journal seal -fold: exit $?" ""
"$new" journal unseal -store "$d/s" >"$d/o" 2>&1; say "journal unseal: exit $?" "$(grep -o '"objecttxn"' "$d/s/FORMAT.json" || echo 'FORMAT.json has no objecttxn')"
"$pin" verify -store "$d/s" -deep >"$d/o" 2>&1; say "the pin's verify -deep afterwards: exit $?" "$(tail -1 "$d/o" | cut -c1-120)"
rm -rf "$d"
