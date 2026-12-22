# reads.sh CORPUS STORES OUT: interleaved reads over HTTP from chunks (cdc), a copy of them (aa) and edited sources (new); every byte compared
set -eu
C=$1; O=$2; R=$3; export AWS_ACCESS_KEY_ID=AKIAZEROS3EXAMPLE01 AWS_SECRET_ACCESS_KEY=zeros3exampleSecretKeyForM1TestingOnly01
[ -d "$O/aa" ] || cp -a "$O/cdc" "$O/aa"
"$S/bin/base" serve -store "$O/cdc" -addr 127.0.0.1:9301 2>/dev/null & P1=$!
"$S/bin/base" serve -store "$O/aa" -addr 127.0.0.1:9302 2>/dev/null & P2=$!
"$S/bin/new" serve -store "$O/edited" -addr 127.0.0.1:9303 2>/dev/null & P3=$!
trap 'kill $P1 $P2 $P3' EXIT; sleep 1
A="cdc=9301:$P1,aa=9302:$P2,new=9303:$P3"; b="$S/bench/bench"; : >"$R"
"$b" range -corpus "$C" -arms $A -size 4096 -count 40 -rounds 3 | sed 's/^/4K\t/' >>"$R"
"$b" range -corpus "$C" -arms $A -size 1048576 -count 8 -rounds 3 | sed 's/^/1M\t/' >>"$R"
"$b" read -corpus "$C" -arms $A -rounds 6 | sed 's/^/whole\t/' >>"$R"
for n in 1 4; do "$b" conc -corpus "$C" -arms $A -size 4096 -clients $n -count 1500 -rounds 2 >>"$R"; "$b" conc -corpus "$C" -arms $A -size 0 -clients $n -count 12 -rounds 2 >>"$R"; done
