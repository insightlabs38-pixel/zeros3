#!/usr/bin/env bash
# The capsule's life on real data, by the command line. lab.sh ZEROS3 DATA PYTHON CODE
# DATA from make_data.py and make_arrays.py. Prints one JSON line per step with wall seconds; raw/lab.txt.
set -euo pipefail
Z=$1 D=$2 PY=$3 C=$4 W=$(mktemp -d) P=9419 Q=9420
export AWS_ACCESS_KEY_ID=labkey AWS_SECRET_ACCESS_KEY=labsecretkey0123 NO_PROXY=127.0.0.1 no_proxy=127.0.0.1
U=http://127.0.0.1:$P V=http://127.0.0.1:$Q
S1=$W/s1 S2=$W/s2 PIDS=()
trap 'kill ${PIDS[@]} 2>/dev/null || true; rm -rf "$W"' EXIT
t0() { T=$(date +%s.%N); }
t1() { python3 -c "import sys; print(round(float(sys.argv[2]) - float(sys.argv[1]), 3))" "$T" "$(date +%s.%N)"; }
step() { echo "{\"step\": \"$1\", \"s\": $2${3:+, $3}}"; }
get() { python3 -c "import json,sys; x=json.load(sys.stdin); print(eval(sys.argv[1]))" "$1"; }
mb() { du -sb "$1" | awk '{printf "%.1f", $1/1e6}'; }
serve() { "$Z" serve -store "$1" -addr 127.0.0.1:$2 >>"$W/log.$2" 2>&1 & PIDS+=($!); for _ in $(seq 200); do curl -s -o /dev/null http://127.0.0.1:$2 && return; sleep 0.05; done; }
stop() { kill ${PIDS[-1]}; wait ${PIDS[-1]} || true; unset 'PIDS[-1]'; }

# the run's roots, offline
t0; CK=$("$Z" checkpoint save -store $S1 $D/ckpt1 | get 'x["root"]["tree"]'); step "checkpoint save, 166 MB" $(t1)
t0; DA=$("$Z" tree import -store $S1 $D/corpus1 | get 'x["root"]["tree"]'); step "tree import of the corpus, 22 shards" $(t1)
t0; GR=$("$Z" tree import -store $S1 $D/arrays1 | get 'x["root"]["tree"]'); step "tree import of the arrays" $(t1)
before=$(mb $S1)
serve $S1 $P
R="-role ckpt=checkpoint -role data=corpus,order=order.txt,seed=219 -role grid=array"
t0; "$Z" capture create -endpoint $U -name plain ckpt=tree:$CK data=tree:$DA grid=tree:$GR >/dev/null; step "capture create, the same members (control)" $(t1)
t0; E=$("$Z" experiment create -endpoint $U -name pythia-tiny $R ckpt=tree:$CK data=tree:$DA grid=tree:$GR | get 'x["series"]'); step "experiment create (capsule 1)" $(t1)
stop
step "store, MB: before / with capsule 1" 0 "\"before\": $before, \"after\": $(mb $S1)"

# the next state: the same weights in another layout, and the corpus changed
t0; "$Z" checkpoint save -store $S1 $D/ckpt2 $CK >/dev/null; step "checkpoint save, DCP layout" $(t1) "\"store_mb\": $(mb $S1)"
"$Z" tree sync -store $S1 $D/corpus2 $DA >/dev/null
serve $S1 $P
t0; "$Z" experiment take -endpoint $U $E >/dev/null; step "experiment take (capsule 2)" $(t1)
"$Z" experiment diff -endpoint $U $E@1 $E@2 | get '[(m["member"], m["status"], m.get("kept"), m.get("added"), m.get("removed"), m.get("changed")) for m in x["members"]]'
stop
# a tuned run from capsule 1: one AdamW step, three files
C3=$("$Z" checkpoint save -store $S1 -like $CK@1 $D/ckpt3 | get 'x["root"]["tree"]')
serve $S1 $P
E3=$("$Z" experiment create -endpoint $U -name tuned -parent $E@1 -role ckpt=checkpoint -role data=corpus,order=order.txt,seed=219 ckpt=tree:$C3 data=tree:$DA | get 'x["series"]')
"$Z" experiment diff -endpoint $U $E@1 $E3@1 | get '[(m["member"], m["status"], m.get("kept"), m.get("changed")) for m in x["members"]]'
echo "== retention and deletion"
"$Z" tree retain -endpoint $U -keep 1 $CK | get 'x' || true
"$Z" tree delete -endpoint $U -gen 1 $CK 2>&1 | cut -c1-140 || true
"$Z" capture prune -endpoint $U -keep 1 $E | get 'x'
"$Z" experiment show -endpoint $U $E@1 | get '[(a["member"], a["ready"]) for a in x["available"]]'
stop

echo "== a temporary derived index lost, the store cold"
rm -rf $S1/plan-cache
sync; echo 3 | tee /proc/sys/vm/drop_caches >/dev/null 2>&1 || true
t0; "$Z" experiment show -store $S1 -verify $E@2 | get '[(a["member"], a["data"]) for a in x["available"]]'; step "experiment show -verify, cold" $(t1)

echo "== export and restore elsewhere"
serve $S1 $P
for c in gzip lzma; do
  t0; "$Z" experiment export -endpoint $U -compression $c -out $W/e2.$c.tar $E@2 >/dev/null; step "experiment export $c" $(t1) "\"mb\": $(mb $W/e2.$c.tar)"
done
t0; "$Z" experiment restore -from $W/e2.gzip.tar -out $W/restored $E@2 | get 'x["recovered"], [(p["member"], p["data"]) for p in x["parts"]]'; step "experiment restore from the gzip archive, checked" $(t1)
t0; "$PY" $C/expreader.py $W/restored 0 1; step "independent reader (PyTorch, tarfile, zarr-python)" $(t1)
echo "== the plain way: the directories as tar, and sha256sum"
t0; (cd $D && find ckpt2 corpus2 arrays1 -type f -print0 | sort -z | xargs -0 sha256sum > $W/SUMS && tar -cf - ckpt2 corpus2 arrays1 -C $W SUMS | gzip -1 > $W/plain.tar.gz); step "tar.gz with sha256sum" $(t1) "\"mb\": $(mb $W/plain.tar.gz)"
t0; mkdir $W/plain && (cd $W/plain && tar -xzf $W/plain.tar.gz && sha256sum --quiet -c SUMS); step "untar and sha256sum -c" $(t1)

echo "== another server, by what it lacks; first usable reads there"
mkdir -p $S2; serve $S2 $Q
t0; "$Z" capture send -from $U -to $V $E@2 | get 'x'; step "capture send of capsule 2" $(t1)
CKG=$("$Z" experiment show -endpoint $V $E@2 | get '[p["generation"] for p in x["parts"] if p["member"]=="ckpt"][0]')
t0; "$Z" experiment samples -endpoint $V -n 1 $E@2 data > $W/first.tar; step "first sample of epoch 0, from server 2" $(t1) "\"bytes\": $(stat -c %s $W/first.tar)"
t0; "$Z" experiment samples -endpoint $V -epoch 1 -n 1000 $E@2 data > $W/thousand.tar; step "1000 samples of epoch 1, from server 2" $(t1) "\"mb\": $(mb $W/thousand.tar)"
t0; "$Z" checkpoint cat -endpoint $V -gen $CKG -slice 0:4096,: $CK gpt_neox.embed_in.weight > $W/rows.bin; step "4096 rows of the embedding, from server 2" $(t1) "\"bytes\": $(stat -c %s $W/rows.bin)"
"$Z" experiment samples -endpoint $V -list -epoch 1 -n 3 $E@2 data | get '[s["shard"].split("/")[-1] + ":" + s["key"] for s in x]'
"$PY" - "$W/restored/ckpt/" "$W/rows.bin" <<'P'
import sys, torch, torch.distributed.checkpoint as dcp
d = sys.argv[1]
md = dcp.FileSystemReader(d).read_metadata()
sd = {k: torch.empty(v.size, dtype=v.properties.dtype) for k, v in md.state_dict_metadata.items()}
dcp.load(sd, storage_reader=dcp.FileSystemReader(d), no_dist=True)
rows = sd["gpt_neox.embed_in.weight"][:4096].contiguous().view(-1).view(torch.uint8).numpy().tobytes()
print("rows read from server 2 equal what PyTorch loads:", rows == open(sys.argv[2], "rb").read())
P
t0; "$Z" experiment export -endpoint $V -compression off -out $W/e2.off.tar $E@2 >/dev/null; step "full: an archive of server 2 (no compression)" $(t1)
t0; "$Z" experiment restore -from $W/e2.off.tar -out $W/full2 $E@2 >/dev/null; step "full: restore it, checked" $(t1)
