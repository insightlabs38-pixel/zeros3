# reads.sh CORPUS STORES OUT: interleaved reads of baseline chunks (cdc), the same again (aa) and declared sources (src)
set -eu
C=$1; O=$2; R=$3; S=$(dirname "$(dirname "$(readlink -f "$0")")"); export AWS_ACCESS_KEY_ID=AKIAZEROS3EXAMPLE01 AWS_SECRET_ACCESS_KEY=zeros3exampleSecretKeyForM1TestingOnly01
[ -d "$O/aa" ] || cp -a "$O/cdc" "$O/aa"
"$S/bin/base" serve -store "$O/cdc" -addr 127.0.0.1:9101 2>/dev/null & P1=$!
"$S/bin/base" serve -store "$O/aa" -addr 127.0.0.1:9102 2>/dev/null & P2=$!
"$S/bin/new" serve -store "$O/made" -addr 127.0.0.1:9104 2>/dev/null & P3=$!
trap 'kill $P1 $P2 $P3' EXIT; sleep 1
A="cdc=9101:$P1,aa=9102:$P2,src=9104:$P3"; X="$S/bench/bench"
: >"$R"
$X range -corpus "$C" -arms "$A" -rounds 3 -count 30 -size 4096 >>"$R"
$X range -corpus "$C" -arms "$A" -rounds 3 -count 8 -size 1048576 >>"$R"
$X read -corpus "$C" -arms "$A" -rounds 6 >>"$R"
for c in 1 4 16; do $X conc -corpus "$C" -arms "$A" -rounds 3 -clients $c -count $((600/c)) -size 4096 >>"$R"; done
for c in 1 4; do $X conc -corpus "$C" -arms "$A" -rounds 3 -clients $c -count $((32/c)) -size 0 >>"$R"; done
