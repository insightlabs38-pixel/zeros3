# run.sh CORPUS ROUND ARM...: read arms, one JSON line each; in a private mount namespace
cd $(dirname $0); c=$1; r=$2; shift 2; mkdir -p mnt; PATH=$PATH:$PWD/../tools; export LD_LIBRARY_PATH=$PWD/../tools/lib
up() { for i in $(seq 200); do mountpoint -q mnt && return; sleep 0.05; done; echo "{\"arm\":\"$1\",\"error\":\"no mount\"}"; exit 1; }
serve() { ./z3 serve -access-key hold -secret-key holdsecret -store sb.$c -addr 127.0.0.1:9292 2>/dev/null & SP=$!; sleep 0.8; }
snap=$(grep -oE "[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f-]{22}" snap.$c | head -1)
for a in "$@"; do SP=; case $a in
 ext4) python3 bench.py $c ext4;;
 treeA|treeB) ./z3 mount -store st.$c tree:$(cat tree.$c) mnt >/dev/null & P=$!; up $a; python3 bench.py mnt $a $P; umount mnt; wait $P;;
 snapshot) ./z3 mount -store sb.$c snapshot:$snap mnt >/dev/null & P=$!; up $a; python3 bench.py mnt $a $P; umount mnt; wait $P;;
 rclone) serve; ./rcl mount z3:bkt mnt --read-only --dir-cache-time 1h --attr-timeout 1h --vfs-cache-mode off --no-modtime 2>rc.err & P=$!; up $a; timeout 90 python3 bench.py mnt $a $SP; umount mnt; wait $P; kill $SP; wait $SP;;
 s3) serve; AWS_ACCESS_KEY_ID=hold AWS_SECRET_ACCESS_KEY=holdsecret NO_PROXY=127.0.0.1 no_proxy=127.0.0.1 ../dl/ms3/bin/mount-s3 bkt mnt -f --read-only --endpoint-url http://127.0.0.1:9292 --region us-east-1 --force-path-style --metadata-ttl indefinite >ms.err 2>&1 & P=$!; sleep 1; up $a; timeout 90 python3 bench.py mnt $a $SP; umount mnt; wait $P; kill $SP; wait $SP;;
esac; done | sed -u "s/^{/{\"corpus\": \"$c\", \"round\": $r, /"
