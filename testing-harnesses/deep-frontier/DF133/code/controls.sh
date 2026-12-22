# controls.sh CORPUS DIR: uploads each control, claims its recipe by adopt and by create, and checks nothing changed
C=$1; O=$2; S=$(dirname "$(dirname "$(readlink -f "$0")")"); rm -rf $O; mkdir -p $O; sed -n p $C/CONTROLS.tsv > $O/MANIFEST.tsv; for f in $C/ctl-*; do ln -s $f $O/; done
$S/bin/new serve -store $O/store -addr 127.0.0.1:9107 2>$O/log & P=$!; sleep .6
$S/bench/bench put -corpus $O -arms c=9107:$P
a0=$(du -sB1 $O/store | cut -f1)
while IFS=$'\t' read -r k n h; do
	for v in adopt put; do key=$k; [ $v = put ] && key=new-$k
	c0=$(awk '{print ($14+$15)*10}' /proc/$P/stat)
	r=$($S/bin/new source $v -endpoint http://127.0.0.1:9107 -recipe $C/$k.json -sha256 $h s3://b/$key 2>&1 | sed 's/.*status/status/' | cut -c1-90)
	echo "$k $v: $r (server cpu $(( $(awk '{print ($14+$15)*10}' /proc/$P/stat) - c0 )) ms)"; done
done < $C/CONTROLS.tsv
echo "allocated before $a0 after $(du -sB1 $O/store | cut -f1); features $(tr -d '\n ' < $O/store/FORMAT.json | grep -o 'source1' || echo 'without source1')"
$S/bench/bench read -corpus $O -arms c=9107:$P -rounds 2 | tail -1
kill $P
