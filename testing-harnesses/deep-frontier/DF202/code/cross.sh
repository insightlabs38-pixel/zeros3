#!/usr/bin/env bash
# cross.sh WORK LINUX PIN GUEST: one application's data between Linux and FreeBSD. GUEST is a command that runs a shell line in the
# guest (ssh root@...), where the FreeBSD build is /t4/zeros3. The Go source tree is the data, with a sparse file beside it.
set -euo pipefail; unset AWS_ACCESS_KEY_ID AWS_SECRET_ACCESS_KEY AWS_REGION # the built-in test credentials
w=$1 lx=$2 pin=$3 g=$4; rm -rf "$w"; mkdir -p "$w"; cd "$w"
say() { echo "$(date -u +%T) $*"; }
sums='find . -type f | LC_ALL=C sort | while IFS= read -r f; do printf "%s  %s\n" "$( (sha256sum "$f" 2>/dev/null || sha256 -r "$f") | cut -c1-64)" "$f"; done'
mkdir src; cp -r "$(go env GOROOT)/src/net" "$(go env GOROOT)/src/crypto" src/; ln -s net/http src/link
dd if=/dev/urandom of=src/sparse bs=1M count=3 seek=40 status=none; truncate -s 90M src/sparse
(cd src; eval "$sums") > want; tar cSf - src | $g 'rm -rf /t4/w; mkdir -p /t4/w; tar xf - -C /t4/w'
"$lx" serve -store ls -addr 127.0.0.1:9400 2> ls.log & sp=$!; trap 'kill $sp 2>/dev/null || true' EXIT; sleep 1
ep=http://127.0.0.1:9400
curl -sSf --noproxy '*' -H 'x-amz-content-sha256: UNSIGNED-PAYLOAD' -o /dev/null --aws-sigv4 aws:amz:us-east-1:s3 --user AKIAZEROS3EXAMPLE01:zeros3exampleSecretKeyForM1TestingOnly01 -X PUT $ep/b
R="-R 9400:127.0.0.1:9400"
say "FreeBSD client, Linux server"
$g $R "cd /t4/w; /t4/zeros3 sync -endpoint $ep src s3://b/p/ | tail -1; T=\$(/t4/zeros3 tree create -endpoint $ep | grep '\"tree\"' | cut -d'\"' -f4); echo \$T > tree; /t4/zeros3 tree sync -endpoint $ep src \$T | tail -c 300; echo x >> src/net/net.go; /t4/zeros3 tree sync -endpoint $ep src \$T | tail -c 300; /t4/zeros3 tree export -endpoint $ep -out back \$T > /dev/null; diff -r src back && echo exported again: same" 2>&1 | cut -c1-300 || true
T=$($g 'cat /t4/w/tree'); "$lx" tree export -endpoint $ep -out one "$T" > /dev/null
kill $sp; wait $sp || true
echo "$T" > tree; "$lx" tree export -store ls -gen 2 -out two "$T" >/dev/null
(cd two; eval "$sums") > got; cmp got want && say "same content through FreeBSD: $(wc -l < got) files" || diff got want | head -4
say "the pin verifies the store the FreeBSD client filled"; "$pin" verify -store ls -deep | tail -2
say "the Linux store on FreeBSD"; tar cSf - ls | $g 'tar xf - -C /t4/w; cd /t4/w; /t4/zeros3 verify -store ls -deep | tail -2; /t4/zeros3 tree export -store ls -out from "$(cat tree)" > /dev/null; diff -r from src && echo same'
say "a FreeBSD server killed while it is written to, five times; then its store on Linux"
$g 'cd /t4/w; cat > kill.sh; sh kill.sh 2>/dev/null; tar cSf - fs' > fs.tar <<'K'
exec 3>&1 1>&2
for i in 1 2 3 4 5; do
	/t4/zeros3 serve -store fs -addr 127.0.0.1:9500 2>> fs.log & p=$!; sleep 2
	[ $i = 1 ] && /t4/zeros3 tree create -endpoint http://127.0.0.1:9500 | grep '"tree"' | cut -d'"' -f4 > ft
	( n=0; while /t4/zeros3 tree write -endpoint http://127.0.0.1:9500 "$(cat ft)" "f$i.$n" < src/net/dial.go > /dev/null 2>&1; do echo "f$i.$n" >> acked; n=$((n+1)); done ) & c=$!
	/t4/zeros3 tree sync -endpoint http://127.0.0.1:9500 src/net "$(cat ft)" "d$i" > /dev/null 2>&1 & y=$!
	sleep $((2+i)); kill -9 $p; wait $p $c $y 2>/dev/null
done
exec 1>&3
K
tar xf fs.tar; $g 'cat /t4/w/acked' > acked; ft=$($g 'cat /t4/w/ft')
"$pin" verify -store fs -deep | tail -2; "$pin" tree export -store fs -out ff "$ft" > /dev/null
n=0; while read -r f; do cmp -s "ff/$f" src/net/dial.go || { echo "LOST $f"; exit 1; }; n=$((n+1)); done < acked
say "$n acknowledged writes, all there"
