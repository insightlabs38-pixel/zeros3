# settle.sh Z OWNER: bytes on disk after a restore, and after gc and repack
Z=$1; O=$2
rm -rf c; cp -a store c; OWNER=$O STORE=$PWD/c ./lab -test.run '^TestLab191Lose$' >/dev/null; $Z gc -store c -apply >/dev/null; $Z repack -store c -apply -max-live-percent 100 >/dev/null
echo "without $O: $(du -sB1 c | cut -f1)"
./z archive create -store store -scope s3://apps/$O -compression gzip -out x.tar >/dev/null 2>&1
for m in "" "-wire-link-mbit 100" stop; do rm -rf s; cp -a c s
if [ "$m" = stop ]; then $Z archive import -store s x.tar >/dev/null; else $Z serve -store s -addr 127.0.0.1:9191 >/dev/null 2>&1 & P=$!; sleep .5; W=$($Z archive import $m -endpoint http://127.0.0.1:9191 x.tar | grep wire); kill $P; wait $P; fi
a=$(du -sB1 s | cut -f1);  $Z gc -store s -apply >/dev/null; $Z repack -store s -apply >/dev/null 2>&1; echo "$O [${m:-raw}] $W after $a, settled $(du -sB1 s | cut -f1)"; W=; done; rm -rf s c x.tar
