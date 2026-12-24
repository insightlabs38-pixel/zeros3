#!/bin/bash
# One CI job per version, each on a "fresh machine" (empty local cache), against a server that has the cache of the versions before.
#   ci.sh MODULE "V0 V1 ..." RTT_MS MBIT OUT.jsonl [ARMS]     V0 seeds and is not timed. MBIT 0: direct loopback; SEED0=1: V0 is timed too, against an empty cache
# needs: Z3 (binary), PEERS, RELAY (code/lab), WORK (scratch directory), GOMODCACHE filled
set -u
M=$1 VS=$2 RTT=$3 MBIT=$4 OUT=$5 ARMS=${6:-"none archive objects gocache"}
export AWS_ACCESS_KEY_ID=AKIAZEROS3EXAMPLE01 AWS_SECRET_ACCESS_KEY=zeros3exampleSecretKeyForM1TestingOnly01 AWS_REGION=us-east-1 # the documented test pair, never the caller's
export GOFLAGS=-mod=mod GOTOOLCHAIN=local GOPROXY=${GOPROXY:-https://proxy.golang.org} TZ=UTC
B=$WORK/ci; rm -rf $B; mkdir -p $B; declare -A EP SP TREE DIR; port=9200; pids=
for v in $VS; do
	go mod download $M@$v 2>/dev/null; mkdir -p $B/src/$v; cp -r $GOMODCACHE/$(echo $M | sed 's/[A-Z]/!\L&/g')@$v $B/src/$v/w; chmod -R u+w $B/src/$v
	(cd $B/src/$v/w && go mod download 2>/dev/null; GOCACHE=$B/warm go list -deps ./... >/dev/null 2>&1)
done; rm -rf $B/warm
for a in $ARMS; do
	[ $a = none ] && continue
	port=$((port+2)); $Z3 serve -store $B/store-$a -addr 127.0.0.1:$port >$B/$a.log 2>&1 & SP[$a]=$!; pids="$pids $!"; EP[$a]=http://127.0.0.1:$port; DIR[$a]=http://127.0.0.1:$port
	if [ $MBIT != 0 ]; then $RELAY 127.0.0.1:$((port+1)) 127.0.0.1:$port $RTT $MBIT $B/$a.count & pids="$pids $!"; EP[$a]=http://127.0.0.1:$((port+1)); fi
done
trap 'kill $pids 2>/dev/null' EXIT; sleep 1.5
mk() { python3 - "$1" "$2" <<'P'
import sys,hmac,hashlib,datetime,urllib.request
ep,b=sys.argv[1:];h=ep[7:];ak,sk="AKIAZEROS3EXAMPLE01","zeros3exampleSecretKeyForM1TestingOnly01"
n=datetime.datetime.now(datetime.timezone.utc).strftime('%Y%m%dT%H%M%SZ');e=hashlib.sha256(b'').hexdigest()
c=f"PUT\n/{b}\n\nhost:{h}\nx-amz-content-sha256:{e}\nx-amz-date:{n}\n\nhost;x-amz-content-sha256;x-amz-date\n{e}"
m=lambda k,s:hmac.new(k,s.encode(),hashlib.sha256).digest();s=f"{n[:8]}/us-east-1/s3/aws4_request"
g=m(m(m(m(("AWS4"+sk).encode(),n[:8]),"us-east-1"),"s3"),"aws4_request")
x=m(g,f"AWS4-HMAC-SHA256\n{n}\n{s}\n{hashlib.sha256(c.encode()).hexdigest()}").hex()
urllib.request.urlopen(urllib.request.Request(f"{ep}/{b}",method="PUT",headers={"X-Amz-Date":n,"X-Amz-Content-Sha256":e,"Authorization":f"AWS4-HMAC-SHA256 Credential={ak}/{s}, SignedHeaders=host;x-amz-content-sha256;x-amz-date, Signature={x}"}))
P
}
for a in $ARMS; do
	case $a in archive|objects) mk ${DIR[$a]} cache ;; gocache*) TREE[$a]=$($Z3 gocache create -endpoint ${DIR[$a]}) ;; esac
done
stat() { awk '{print ($14+$15)*10}' /proc/$1/stat; }
job() { # arm version url
	local a=$1 v=$2 ep=$3 L=$B/local; rm -rf $L; mkdir $L; cd $B/src/$v/w; unset GOCACHEPROG; export GOCACHE=$L
	case $a in
	archive) $PEERS load $ep cache c.tzst $L 2>/dev/null ;;
	objects) export GOCACHEPROG="$PEERS objects $ep cache $L/o" ;;
	gocache*) export GOCACHEPROG="$Z3 gocache run -v -endpoint $ep -tree ${TREE[$a]} -dir $L/z" ;;
	esac
	${CMD:-go vet ./...} >$B/$a.$v.out 2>$B/$a.$v.err
	[ $a != archive ] || $PEERS save $ep cache c.tzst $L
	cd $B
}
i=0
for v in $VS; do
	i=$((i+1)); list=$ARMS; [ $((i%2)) = 0 ] && list=$(echo $ARMS | tr ' ' '\n' | tac)
	for a in $list; do
		if [ $i = 1 ] && [ -z "${SEED0:-}" ]; then [ $a = none ] || job $a $v ${DIR[$a]}; continue; fi
		ep=${EP[$a]:-}; s0=0; c0="0 0"; [ $a != none ] && s0=$(stat ${SP[$a]}); [ $MBIT != 0 ] && [ $a != none ] && c0=$(cat $B/$a.count)
		TIMEFORMAT='%R %U %S'; t=$( { time job $a $v "$ep" >/dev/null 2>&1; } 2>&1 | tail -1 ); sleep .2
		s1=0; c1="0 0"; [ $a != none ] && s1=$(stat ${SP[$a]}); [ $MBIT != 0 ] && [ $a != none ] && c1=$(cat $B/$a.count)
		st=0; [ $a != none ] && st=$(du -sB1 $B/store-$a | cut -f1)
		echo "$a $v $RTT $MBIT $t $s0 $s1 $c0 $c1 $st" | awk '{printf "{\"arm\":\"%s\",\"version\":\"%s\",\"rtt_ms\":%s,\"mbit\":%s,\"wall_s\":%s,\"client_cpu_s\":%.2f,\"server_cpu_s\":%.2f,\"up_mb\":%.2f,\"down_mb\":%.2f,\"store_mb\":%.1f}\n",$1,$2,$3,$4,$5,$6+$7,($9-$8)/1000,($12-$10)/1e6,($13-$11)/1e6,$14/1e6}' | tee -a $OUT
		grep -h 'gocache: {' $B/$a.$v.err 2>/dev/null | sed 's/^zeros3 //' >> $OUT.log
		sort $B/$a.$v.err | grep -v 'zeros3 gocache\|^go: ' > $B/$a.$v.vet
		[ -f $B/none.$v.vet ] && ! cmp -s $B/none.$v.vet $B/$a.$v.vet && echo "RESULT DIFFERS $a $v"
	done
done
exit 0
