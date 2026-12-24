cd $(dirname $0); : > read.jsonl
set -- "ext4 treeA snapshot rclone s3 treeB" "treeB s3 rclone snapshot treeA ext4" "snapshot treeA ext4 s3 treeB rclone"
for r in 1 2 3; do for c in code libs adverse; do eval "o=\${$r}"; unshare -m bash run.sh $c $r $o >> read.jsonl 2>>all.err; done; done
# write arms
cat > wrun.sh <<'W'
cd $(dirname $0); c=$1; r=$2; shift 2; W=$PWD; PATH=$PATH:$W/../tools
up() { for i in $(seq 200); do mountpoint -q mnt && return; sleep 0.05; done; echo no mount; exit 1; }
for a in "$@"; do case $a in
 ext4) rm -rf e; mkdir e; python3 wbench.py e ext4 $W/$c.tar "" "$ONLY";;
 rwA|rwB) rm -rf sw; ID=$(./z3 tree create -store sw | python3 -c 'import json,sys;print(json.load(sys.stdin)["tree"])'); ./z3 mount -rw -store sw tree:$ID mnt >/dev/null & sleep 0.5; up; P=$(pgrep -f "z3 mount -rw -store sw" | head -1)
  python3 wbench.py mnt $a $W/$c.tar $P "$ONLY"; umount mnt; wait; ./z3 tree check -store sw $ID >/dev/null || echo "{\"check\":\"FAILED\"}";;
 rclonew) rm -rf sw rcache; ./z3 serve -access-key hold -secret-key holdsecret -store sw -addr 127.0.0.1:9292 2>/dev/null & SP=$!; sleep 0.8; ./rcl mkdir z3:bkt; ./rcl mount z3:bkt mnt --vfs-cache-mode writes --cache-dir $W/rcache --vfs-write-back 0s 2>rcw.err & P=$!; up; ONLY= timeout 120 python3 wbench.py mnt rclonew $W/$c.tar $SP untar,seqw,small,rename,rm,cp; umount mnt; wait $P; kill $SP; wait $SP;;
esac; done | sed -u "s/^{/{\"corpus\": \"$c\", \"round\": $r, /"
W
tar -C code -cf code.tar django-5.2.20; tar -C libs -cf libs.tar pyarrow; : > write.jsonl
for r in 1 2 3; do for c in code libs; do case $r in 1) o="ext4 rwA rclonew rwB";; 2) o="rwB rclonew rwA ext4";; *) o="rwA ext4 rwB rclonew";; esac; unshare -m bash wrun.sh $c $r $o >> write.jsonl 2>>all.err; done; done; echo finished
