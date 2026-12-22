# lifecycle.sh CORPUS DIR (DF133's, for edited sources; bin/older is a build without source1, bin/base the baseline): snapshot + bundle, managed remote backup + restore, replication with and without closures, old build refusal
C=$1; O=$2; N=$S/bin/new; rm -rf $O; mkdir -p $O
export AWS_ACCESS_KEY_ID=AKIAZEROS3EXAMPLE01 AWS_SECRET_ACCESS_KEY=zeros3exampleSecretKeyForM1TestingOnly01
export ZEROS3_REMOTE_ACCESS_KEY_ID=$AWS_ACCESS_KEY_ID ZEROS3_REMOTE_SECRET_ACCESS_KEY=$AWS_SECRET_ACCESS_KEY
start() { $S/bin/${3:-new} serve -store $O/$1 -addr 127.0.0.1:$2 2>>$O/$1.log & eval "P$2=$!"; for i in $(seq 60); do curl -s -o /dev/null http://127.0.0.1:$2/ && break; sleep .05; done; }
stop() { eval "kill \$P$1; wait \$P$1" 2>/dev/null; }
check() { eval "p=\$P$2"; $S/bench/bench read -corpus $C -arms $1=$2:$p -rounds 2 | tail -1; }
al() { du -sB1 $O/$1 | cut -f1; }
start a 9111; $S/bench/bench put -corpus $O -arms a=9111:$P9111 >/dev/null 2>&1; 
$S/bench/bench mkb -keys b -arms a=9111:$P9111 >/dev/null 2>&1
while IFS=$'\t' read -r k n h r kind; do $N source put -endpoint http://127.0.0.1:9111 -from $C/$r.json -file $C/$k.bin s3://b/$k; done < $C/MANIFEST.tsv | grep -o '"stored":"[a-z]*"' | sort | uniq -c
echo "source store: $(al a) bytes allocated"
for d in 9112:closure:-authority-closure 9113:chunks:; do IFS=: read -r port name flag <<<"$d"; start $name $port; $S/bench/bench mkb -keys b -arms x=$port:1 >/dev/null 2>&1
	t0=$(date +%s%N); $N replicate -recursive $flag -from http://127.0.0.1:9111 -to http://127.0.0.1:$port s3://b s3://b | tail -1
	echo "replicated ($name): $(( ($(date +%s%N)-t0)/1000000 )) ms, $(al $name) bytes allocated"; check $name $port; stop $port; $N verify -store $O/$name -deep | tail -1; done
start old 9114 older; $S/bench/bench mkb -keys b -arms x=9114:1 >/dev/null 2>&1; $N replicate -recursive -authority-closure -from http://127.0.0.1:9111 -to http://127.0.0.1:9114 s3://b s3://b | tail -1; echo "to a build without source1: $(al old) bytes allocated"; check old 9114; stop 9114
id=$($N snapshot create -endpoint http://127.0.0.1:9111 -json s3://b | grep -o '"snapshot_id": *"[^"]*"' | cut -d'"' -f4); stop 9111
$N bundle export -store $O/a -snapshot $id -out $O/b.zs3b | tail -1; echo "bundle $(stat -c %s $O/b.zs3b) bytes"; $N bundle inspect -in $O/b.zs3b -verify | tail -1
$N bundle import -store $O/imp -in $O/b.zs3b | tail -1; $N verify -store $O/imp -deep | tail -1
start rem 9115; $S/bench/bench mkb -keys backups -arms x=9115:1 >/dev/null 2>&1
$N compact -store $O/a >/dev/null; $N remote init -store $O/a -endpoint http://127.0.0.1:9115 -bucket backups -apply | tail -1
$N remote manage -store $O/a -init -confirm-no-unmanaged-copies -apply | tail -1
$N remote backup create -store $O/a -dest $O/bk | tail -1; $N remote backup verify -artifact $O/bk | tail -1
$N remote backup restore -artifact $O/bk -dest $O/restored -mode local | tail -1
start restored 9116; check restored 9116; stop 9116; $N verify -store $O/restored -deep | tail -1; echo "backup $(al bk), restored $(al restored) bytes allocated"; stop 9115
for b in base older; do echo "$b on the edited store: $($S/bin/$b verify -store $O/restored -deep 2>&1 | tail -1)"; done
