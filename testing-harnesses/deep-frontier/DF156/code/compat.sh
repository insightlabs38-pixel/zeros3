#!/bin/sh
# compat.sh OLD NEW TARBALL: the pin's binary and this one on one store and one set of domains.
# Prints what each says; every line starting with "same" or "DIFFERS" is a byte comparison of all objects.
old=$1 new=$2 tar=$3
w=$(mktemp -d); trap 'kill $pid 2>/dev/null; rm -rf $w' EXIT
export ZEROS3_ACCESS_KEY_ID=compat ZEROS3_SECRET_ACCESS_KEY=compatsecret AWS_ACCESS_KEY_ID=compat AWS_SECRET_ACCESS_KEY=compatsecret
mkdir $w/src && tar xf "$tar" -C $w/src
serve() { $1 serve -store $2 -addr 127.0.0.1:19156 -access-key compat -secret-key compatsecret >$w/serve.log 2>&1 & pid=$!; for i in 1 2 3 4 5 6 7 8 9 10; do sleep 0.3; curl -s -o /dev/null http://127.0.0.1:19156/ && return; done; cat $w/serve.log; }
stop() { kill $pid; wait $pid 2>/dev/null; }
judge() { serve $1 $2; n=0; bad=0; for f in $(cd $w/src && find . -type f | sed 's|^\./||'); do n=$((n+1)); curl -s -f --user compat:compatsecret --aws-sigv4 aws:amz:us-east-1:s3 http://127.0.0.1:19156/b/$f | cmp -s - $w/src/$f || bad=$((bad+1)); done; stop; [ $bad = 0 ] && echo "same: $n objects, $3" || echo "DIFFERS: $bad of $n objects, $3"; }
D="-domain $w/d1 -domain $w/d2 -domain $w/d3"
serve $old $w/S
curl -s -X PUT --user compat:compatsecret --aws-sigv4 aws:amz:us-east-1:s3 http://127.0.0.1:19156/b
$new sync -endpoint http://127.0.0.1:19156 $w/src s3://b/ >$w/s.log 2>&1 || head -c 400 $w/s.log
stop
$old protect init -store $w/S $D -allow-shared-device >/dev/null; $old protect sync -store $w/S >/dev/null; echo "old init and sync: rc $?"
$new protect sync -store $w/S | grep -c '"metadata"' | sed 's/^/new sync on the old configuration, metadata reports: /'
$new protect restore $D $w/R0 2>&1 | tail -1 | cut -c1-160
$old protect sync -store $w/S >/dev/null; echo "old sync after new: rc $?"
$new protect init -store $w/S $D -allow-shared-device >/dev/null; $new protect sync -store $w/S >$w/sync; echo "new init and sync: rc $?"; grep -E '"(generation|published)"' $w/sync
$old protect sync -store $w/S 2>&1 | tail -1; $old protect status -store $w/S 2>&1 | tail -1
$old verify -store $w/S -deep >/dev/null 2>&1; echo "old verify -deep on the store: rc $?"
judge $old $w/S "old server"
rm -rf $w/S $w/d2
$new protect restore $D $w/R >$w/r; echo "new restore, store and one domain gone: rc $?"; grep -E '"(files|packs|deep_verify_ok|domains_read)"' $w/r
judge $new $w/R "new server from the rebuilt store"
$old verify -store $w/R -deep >/dev/null 2>&1; echo "old verify -deep on the rebuilt store: rc $?"
judge $old $w/R "old server from the rebuilt store"
