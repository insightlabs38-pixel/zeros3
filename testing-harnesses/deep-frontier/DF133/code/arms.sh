# arms.sh CORPUS OUT: builds the stores (baseline CDC twice, baseline + archive optimizer, created, adopted) and prints their allocation
set -eu
C=$1; O=$2; S=$(dirname "$(dirname "$(readlink -f "$0")")"); B=$S/bin; export AWS_ACCESS_KEY_ID=AKIAZEROS3EXAMPLE01 AWS_SECRET_ACCESS_KEY=zeros3exampleSecretKeyForM1TestingOnly01
rm -rf "$O"; mkdir -p "$O"
start() { # name binary port
	"$B/$2" serve -store "$O/$1" -addr 127.0.0.1:$3 >"$O/$1.log" 2>&1 & echo $! >"$O/$1.pid"
	for i in $(seq 100); do curl -s -o /dev/null "http://127.0.0.1:$3/" && break; sleep .05; done; }
stop() { kill "$(cat "$O/$1.pid")"; wait "$(cat "$O/$1.pid")" 2>/dev/null || true; }
cpu() { awk '{print ($14+$15)*10}' "/proc/$(cat "$O/$1.pid")/stat"; }
put() { "$S/bench/bench" put -corpus "$C" -arms "$1=$2:$(cat "$O/$1.pid")"; }
declare_() { # name port verb
	c0=$(cpu $1); t0=$(date +%s%N)
	cut -f1 "$C/MANIFEST.tsv" | while read -r k; do
		"$B/new" source $3 -endpoint http://127.0.0.1:$2 -recipe "$C/$k.json" -sha256 "$(awk -v k="$k" -F'\t' '$1==k{print $3}' "$C/MANIFEST.tsv")" "s3://b/$k" >>"$O/$1.$3.json"
	done
	echo "$3	$1	wall_ms=$((($(date +%s%N)-t0)/1000000)) (client processes included)	cpu_ms=$(($(cpu $1)-c0))	$(grep -c '"stored":"source"' "$O/$1.$3.json") source, $(grep -c '"stored":"ordinary"' "$O/$1.$3.json") ordinary"; }
(start cdc base 9101; put cdc 9101; echo "peak alloc cdc $(du -sB1 "$O/cdc" | cut -f1)"; stop cdc)
(start strong base 9103; put strong 9103; stop strong
 TIMEFORMAT="optimize archive: %R s wall, %U s user"; time "$B/base" authority optimize -store "$O/strong" -profile archive -apply >"$O/strong.opt.json")
(start made new 9104; "$S/bench/bench" put -keys "" -corpus /nonexistent -arms "made=9104:$(cat $O/made.pid)" 2>/dev/null >/dev/null || true; declare_ made 9104 put; echo "alloc made before maintenance $(du -sB1 "$O/made" | cut -f1)"; stop made)
(start adopt new 9105; put adopt 9105; declare_ adopt 9105 adopt; stop adopt)
for a in cdc strong made adopt; do
	b=base; case $a in made|adopt) b=new;; esac
	"$B/$b" gc -store "$O/$a" -apply >/dev/null 2>&1 || "$B/$b" gc -store "$O/$a" >/dev/null
	"$B/$b" compact -store "$O/$a" >/dev/null 2>&1; "$B/$b" repack -store "$O/$a" -max-live-percent 100 -apply -recompress >/dev/null 2>&1 || true
	"$B/$b" gc -store "$O/$a" -apply >/dev/null 2>&1 || true
	"$B/$b" verify -store "$O/$a" -deep | tail -1
	echo "alloc	$a	$(du -sB1 "$O/$a" | cut -f1)	apparent $(du -sb "$O/$a" | cut -f1)"
done
