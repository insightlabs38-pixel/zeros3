# arms.sh CORPUS OUT: builds one store per arm through real servers and prints transfer, CPU and allocation.
#  cdc     baseline, uploads                          strong  the same, then the archive optimizer
#  route   baseline's best: the unedited stream declared as an object of its own, uploads, archive optimizer
#  edited  this work: source put -from                edopt   the same, then the archive optimizer
# Expects CORPUS/NAME.sum (TestDF136LabDescribe), bin/base, bin/new and bench/bench under $S.
set -eu
C=$1; O=$2; B=$S/bin; export AWS_ACCESS_KEY_ID=AKIAZEROS3EXAMPLE01 AWS_SECRET_ACCESS_KEY=zeros3exampleSecretKeyForM1TestingOnly01
rm -rf "$O"; mkdir -p "$O"
port() { case $1 in cdc) echo 9201;; strong) echo 9202;; route) echo 9203;; edited) echo 9204;; edopt) echo 9205;; esac; }
arm() {
	a=$1; p=$(port $a); b=$B/base; case $a in ed*) b=$B/new;; esac; L=$O/$a.txt
	"$b" serve -store "$O/$a" -addr 127.0.0.1:$p >"$O/$a.log" 2>&1 & pid=$!
	for i in $(seq 100); do curl -s -o /dev/null "http://127.0.0.1:$p/" && break; sleep .05; done
	cpu() { awk '{print ($14+$15)*10}' /proc/$pid/stat; }
	rx() { awk '/^rchar/{print $2}' /proc/$pid/io; }
	"$S/bench/bench" mkb -keys b -arms "$a=$p:$pid" >/dev/null
	c0=$(cpu); t0=$(date +%s%N)
	if [ $a = route ]; then
		for j in "$C"/*.json; do n=$(basename $j .json); "$b" source put -endpoint http://127.0.0.1:$p -recipe $j -sha256 $(cat "$C/$n.sum") s3://b/src/$n >/dev/null; done; fi
	client=0; sent=0
	case $a in
	ed*) while IFS=$'\t' read -r k n sum r kind; do
			if [ $r = - ]; then "$S/bench/bench" put -keys $k -corpus "$C" -arms "$a=$p:$pid" >/dev/null; sent=$((sent+n)); continue; fi
			/usr/bin/env TIMEFORMAT="%U %S" bash -c "time $b source put -endpoint http://127.0.0.1:$p -from $C/$r.json -file $C/$k.bin s3://b/$k" 2>>"$O/$a.client" | sed "s/^/$k\t/" >>"$O/$a.jsonl"
		done <"$C/MANIFEST.tsv"; client=$(awk '{s+=$1+$2}END{printf "%.0f",s*1000}' "$O/$a.client");;
	*) "$S/bench/bench" put -corpus "$C" -arms "$a=$p:$pid" >/dev/null;;
	esac
	echo "$a	store	wall_ms=$((($(date +%s%N)-t0)/1000000))	server_cpu_ms=$(($(cpu)-c0))	client_cpu_ms=$client	allocated_then=$(du -sB1 "$O/$a" | cut -f1)	peak_rss_kb=$(awk '/VmHWM/{print $2}' /proc/$pid/status)" >$L
	kill $pid; wait $pid 2>/dev/null || true
	case $a in strong|route|edopt)
		TIMEFORMAT="$a	optimize	wall %R s, cpu %U+%S s"; { time "$b" authority optimize -store "$O/$a" -profile archive -apply >"$O/$a.opt.json" 2>/dev/null; } 2>>$L;; esac
	"$b" gc -store "$O/$a" -apply >/dev/null
	"$b" compact -store "$O/$a" >/dev/null 2>&1; "$b" repack -store "$O/$a" -max-live-percent 100 -apply -recompress >/dev/null 2>&1 || true
	"$b" gc -store "$O/$a" -apply >/dev/null 2>&1 || true
	pc=$(du -sB1 "$O/$a/plan-cache" 2>/dev/null | cut -f1 || true); pc=${pc:-0}
	echo "$a	alloc	$(($(du -sB1 "$O/$a" | cut -f1)-pc))	plan_cache	$pc	$("$b" verify -store "$O/$a" -deep | tail -1)" >>$L
}
for a in ${ARMS:-cdc strong route edited edopt}; do arm $a; cat "$O/$a.txt"; done
