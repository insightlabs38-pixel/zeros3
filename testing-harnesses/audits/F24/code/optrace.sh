#!/usr/bin/env bash
# Trace the file-system syscalls of one S3 operation on a real serve process.
# usage: ZBIN=... W=... optrace.sh OUTDIR   (one trace per operation)
set -u
. "$(dirname "$0")/f24lib.sh"
OUT=$1; mkdir -p "$OUT"
TR="openat,write,pwrite64,writev,fsync,fdatasync,rename,renameat,renameat2,unlinkat,ftruncate,fallocate,mkdirat,linkat,symlinkat,sync_file_range,copy_file_range"
head -c 20000 /dev/urandom >"$W/small"; head -c 3000000 /dev/urandom >"$W/large"; head -c $((5<<20)) /dev/urandom >"$W/p1"; head -c 70000 /dev/urandom >"$W/p2"
mark() { date -u +%H:%M:%S.%6N; }
rm -rf "$W/store"; start_serve "$W/store"; c24 mkbucket -b t; c24 raw -m PUT -p /t/base -body "$W/small" >/dev/null; c24 raw -m PUT -p /t/old -body "$W/small" >/dev/null; stop_serve
run() { # name, then a shell command run against the traced server
  local name=$1; shift
  start_serve_strace "$W/store" -tt -y -e trace=$TR -- "${SARGS[@]}" || return 1
  sleep 0.3; local t0; t0=$(mark)
  "$@" >"$OUT/$name.client.txt" 2>&1
  sleep 0.3; local t1; t1=$(mark)
  stop_serve; alive && echo "ENGINE STILL ALIVE after $name" >&2
  awk -v a="$t0" -v b="$t1" '{ if ($2>=a && $2<=b) print }' "$W/strace.out" >"$OUT/$name.trace"
  echo "$name: $(wc -l <"$OUT/$name.trace") syscalls"
}
SARGS=()
run put_small c24 raw -m PUT -p /t/k1 -body "$W/small"
run put_large c24 raw -m PUT -p /t/k2 -body "$W/large"
run overwrite c24 raw -m PUT -p /t/k1 -body "$W/large"
run copy c24 raw -m PUT -p /t/k3 -h "X-Amz-Copy-Source:/t/k2"
run delete c24 raw -m DELETE -p /t/k3
mpu() { local u; u=$(c24 raw -m POST -p /t/mp -q uploads | sed -n 's/.*<UploadId>\(.*\)<\/UploadId>.*/\1/p')
  e1=$(c24 raw -m PUT -p /t/mp -q "partNumber=1&uploadId=$u" -body "$W/p1" | sed -n 's/.*etag=\(.*\)/\1/p')
  e2=$(c24 raw -m PUT -p /t/mp -q "partNumber=2&uploadId=$u" -body "$W/p2" | sed -n 's/.*etag=\(.*\)/\1/p')
  printf '<CompleteMultipartUpload><Part><PartNumber>1</PartNumber><ETag>%s</ETag></Part><Part><PartNumber>2</PartNumber><ETag>%s</ETag></Part></CompleteMultipartUpload>' "$e1" "$e2" >"$W/cmp.xml"
  c24 raw -m POST -p /t/mp -q "uploadId=$u" -body "$W/cmp.xml"; }
run multipart mpu
run open_close true
