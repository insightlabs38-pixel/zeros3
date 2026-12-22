# big.sh OUT: one 1 GiB field with 1% of its values missing and a cut, producer and server cost, reads
set -eu
O=$1; export AWS_ACCESS_KEY_ID=AKIAZEROS3EXAMPLE01 AWS_SECRET_ACCESS_KEY=zeros3exampleSecretKeyForM1TestingOnly01; rm -rf "$O"; mkdir -p "$O"
trap 'kill ${Pbase:-} ${Pnew:-} 2>/dev/null' EXIT
python3 - "$O" <<'P'
import numpy as np, json, sys, hashlib
o=sys.argv[1]; n=1<<27; g=np.random.default_rng(1); s=g.bit_generator.state["state"]
json.dump({"segments":[{"bytes":8*n,"random":dict(generator="pcg64",state=[hex(s["state"])],inc=hex(s["inc"]),**{"as":"<f8"})}]},open(o+"/big.json","w"))
a=g.random(n); e=np.random.default_rng(2); a[e.integers(0,n,n//100)]=np.nan; a=np.delete(a,slice(50_000_000,50_001_111)); a.tofile(o+"/big.bin")
open(o+"/MANIFEST.tsv","w").write("big\t%d\t-\tbig\tsrc\n"%a.nbytes)
P
for a in base new; do p=$([ $a = base ] && echo 9401 || echo 9402); "$S/bin/$a" serve -store "$O/$a" -addr 127.0.0.1:$p 2>/dev/null & P=$!; sleep .7; eval P$a=$P
	"$S/bench/bench" mkb -keys b -arms "$a=$p:$P" >/dev/null
	if [ $a = base ]; then "$S/bench/bench" put -corpus "$O" -arms "$a=$p:$P"; else for k in big again; do
		python3 -c 'import subprocess,sys,resource,time;t=time.time();r=subprocess.run(sys.argv[1:]);u=resource.getrusage(resource.RUSAGE_CHILDREN);print("client wall %.2f s cpu %.2f s rss %d KB"%(time.time()-t,u.ru_utime+u.ru_stime,u.ru_maxrss));sys.exit(r.returncode)' "$S/bin/new" source put -endpoint http://127.0.0.1:$p -from "$O/big.json" -file "$O/big.bin" s3://b/$k; awk '{print "server cpu_ms so far",($14+$15)*10}' /proc/$P/stat; done; fi
	grep VmHWM /proc/$P/status; du -sB1 "$O/$a"; done
A="base=9401:$Pbase,new=9402:$Pnew"; "$S/bench/bench" read -corpus "$O" -arms $A -rounds 4; "$S/bench/bench" range -corpus "$O" -arms $A -size 4096 -count 60 -rounds 3; "$S/bench/bench" range -corpus "$O" -arms $A -size 1048576 -count 20 -rounds 3
