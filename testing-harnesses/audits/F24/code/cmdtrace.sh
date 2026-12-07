#!/usr/bin/env bash
# Trace the file-system syscalls of offline/maintenance commands on a churned store.
# usage: ZBIN=... W=... cmdtrace.sh OUTDIR
set -u
. "$(dirname "$0")/f24lib.sh"
OUT=$1; mkdir -p "$OUT"
TR="openat,write,pwrite64,writev,fsync,fdatasync,rename,renameat,renameat2,unlinkat,ftruncate,fallocate,mkdirat,linkat,sync_file_range"
S=$W/store; rm -rf "$S"
start_serve "$S"; c24 mkbucket -b t; c24 work -b t -ledger "$W/l.jsonl" -seed 5 -ops 60 -keys 24 -workers 4 -mix "small:40,medium:10,large:4,edit:20,delete:10,copy:6"; stop_serve
trc() { local name=$1; shift; strace -f -qq -y -tt -e trace=$TR -o "$OUT/$name.trace" "$ZBIN" "$@" >"$OUT/$name.out" 2>&1; echo "$name rc=$? $(wc -l <"$OUT/$name.trace")"; python3 "$(dirname "$0")/tracesum.py" "$OUT/$name.trace" "$S" >"$OUT/$name.sum"; }
trc open_verify verify -store "$S"
trc seal journal seal -store "$S"
trc prune versions prune -store "$S" -bucket t -keep-last 1 -apply
trc gc gc -store "$S" -apply
trc compact compact -store "$S"
trc repack repack -store "$S" -apply -max-live-percent 90
trc snapcreate snapshot create -store "$S" -bucket t
trc unseal journal unseal -store "$S"
trc seal2 journal seal -store "$S"
# online: open + clean close of serve, and a maintenance pass over HTTP
start_serve_strace "$S" -y -tt -e trace=$TR -- -maintenance all -maintenance-interval 0; sleep 0.5
curl -s -X POST --aws-sigv4 "aws:amz:$REG:s3" --user "$AK:$SK" "$EP/_zeros3/v1/maintenance" >"$OUT/maint.http"; sleep 3
stop_serve; cp "$W/strace.out" "$OUT/serve_maint.trace"; python3 "$(dirname "$0")/tracesum.py" "$OUT/serve_maint.trace" "$S" >"$OUT/serve_maint.sum"
c24 check -ledger "$W/l.jsonl" -pruned 2>&1 | tail -1 || true
