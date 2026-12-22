S=$(dirname "$(dirname "$(readlink -f "$0")")"); C=$S/big; export AWS_ACCESS_KEY_ID=AKIAZEROS3EXAMPLE01 AWS_SECRET_ACCESS_KEY=zeros3exampleSecretKeyForM1TestingOnly01; rm -rf $S/bigst; mkdir $S/bigst
$S/bin/base serve -store $S/bigst/cdc -addr 127.0.0.1:9101 2>/dev/null & P1=$!; $S/bin/new serve -store $S/bigst/src -addr 127.0.0.1:9104 2>/dev/null & P2=$!; sleep 1
$S/bench/bench put -corpus $C -arms cdc=9101:$P1; $S/bench/bench mkb -keys b -arms x=9104:$P2
hw() { grep VmHWM /proc/$1/status | awk '{print $2}'; }; cpu() { awk '{print ($14+$15)*10}' /proc/$1/stat; }
echo "rss after put cdc $(hw $P1) KB"
while IFS=$'\t' read -r k n h; do c=$(cpu $P2); t=$(date +%s%N); $S/bin/new source put -endpoint http://127.0.0.1:9104 -recipe $C/$k.json -sha256 $h s3://b/$k | grep -o '"stored.*'; echo "$k declared in $(( ($(date +%s%N)-t)/1000000 )) ms, server cpu $(( $(cpu $P2)-c )) ms, rss $(hw $P2) KB"; done < $C/MANIFEST.tsv
echo "alloc cdc $(du -sB1 $S/bigst/cdc|cut -f1) src $(du -sB1 $S/bigst/src|cut -f1)"
A=cdc=9101:$P1,src=9104:$P2
$S/bench/bench range -corpus $C -arms $A -rounds 3 -count 60; $S/bench/bench read -corpus $C -arms $A -rounds 4; kill $P1 $P2
