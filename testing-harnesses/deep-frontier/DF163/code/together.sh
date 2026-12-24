#!/bin/bash
# together.sh ZEROS3 WORKDIR SRC1 SRC2: two real servers, a kernel mount, a disk socket, a checkpoint group. SRC1 and SRC2 are releases of one project.
# Needs /dev/fuse, root and rsync-like diff. Prints one line per claim; stops at the first that fails.
set -euo pipefail
z=$1 w=$2 one=$3 two=$4; mkdir -p "$w"; cd "$w"
export AWS_ACCESS_KEY_ID=lab AWS_SECRET_ACCESS_KEY=labsecret AWS_REGION=us-east-1
id() { grep -oE "\"$1\": \"[0-9a-f-]{36}\"" | head -1 | grep -oE '[0-9a-f-]{36}'; }
tree=$($z tree import -store a "$one" | id tree)
python3 - <<'P'
import json,os,struct,random
r=random.Random(163); rows,cols=3000,640; m=[r.randbytes(cols*2) for _ in range(rows)]
def save(p,name,shape,b):
    h=json.dumps({name:{"dtype":"F16","shape":shape,"data_offsets":[0,len(b)]}}).encode(); h+=b' '*(-len(h)%8)
    open(p,'wb').write(struct.pack('<Q',len(h))+h+b)
os.makedirs('ck1',exist_ok=True); os.makedirs('ck2',exist_ok=True)
save('ck1/model.safetensors','q',[rows,cols],b''.join(m))
for k in range(4): save(f'ck2/mp_rank_{k:02d}.safetensors','q',[rows,cols//4],b''.join(x[k*cols//2:(k+1)*cols//2] for x in m))
P
ck=$($z checkpoint save -store a ck1 | id tree); $z checkpoint save -store a ck2 "$ck" > save2.json
grep -E '"(node|block)_bytes"' save2.json | tr -d ' \n'; echo " bytes for the second layout of $(du -cb ck2/* | tail -1 | cut -f1)"
$z volume create -store a -size 64M > vol.json; vol=$(id volume < vol.json)
mkdir -p ma mb
$z serve -store a -addr 127.0.0.1:9201 -mount-rw ma=tree:"$tree" -nbd "$w/nbd" -nbd-write > a.log 2>&1 & A=$!
$z serve -store b -addr 127.0.0.1:9202 > b.log 2>&1 & B=$!
trap 'kill $A $B ${M:-} 2>/dev/null || true; wait; umount -l "$w/ma" "$w/mb" 2>/dev/null || true' EXIT
for i in $(seq 50); do mountpoint -q ma && curl -s -o /dev/null 127.0.0.1:9202 && break; sleep 0.1; done
diff -r ma "$one" && echo "mount equals the first release"
rm -rf ma/* ma/.[!.]* 2>/dev/null || true; cp -r "$two"/. ma/; cp --reflink=auto ma/PKG-INFO ma/copy 2>/dev/null || true; sync ma; python3 -c "import os;f=os.open('ma',0);os.fsync(f)"
send() { $z transfer -from http://127.0.0.1:9201 -to http://127.0.0.1:9202 -from-access-key lab -from-secret-key labsecret -to-access-key lab -to-secret-key labsecret "$@" | grep -E 'status|bytes_sent|base' | tr -d ' \n'; echo; }
echo "transfer of the mounted tree: $(send -tree "$tree")"
echo "transfer of the group: $(send -tree "$ck" -gen 1)"; echo "its other layout: $(send -tree "$ck" -gen 2)"
echo "transfer of the disk: $(send -volume "$vol")"
curl -s -o /dev/null --aws-sigv4 aws:amz:us-east-1:s3 -u lab:labsecret -X PUT http://127.0.0.1:9202/out
$z compose -endpoint http://127.0.0.1:9202 -tar tree:"$tree" s3://out/release.tar | grep '"size"' | tail -1
kill $A; wait $A || true; rm -rf a
curl -s --aws-sigv4 aws:amz:us-east-1:s3 -u lab:labsecret http://127.0.0.1:9202/out/release.tar | (mkdir -p t; tar x -C t); rm -f t/copy
diff -r t "$two" && echo "composed tar equals the second release"
kill $B; wait $B || true
$z mount -store b tree:"$tree" mb > m.log 2>&1 & M=$!; for i in $(seq 50); do mountpoint -q mb && break; sleep 0.1; done
diff -r --exclude=copy mb "$two" && echo "the destination's own mount equals the second release, without the source"
umount mb; wait $M || true
$z checkpoint restore -store b -gen 2 -out r2 "$ck" > /dev/null; diff -r r2 ck2 && echo "restored group equals the second layout"
$z verify -store b -deep | tail -1
