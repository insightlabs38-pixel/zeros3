#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
root="$base/zs-geo-metadata3260";mkdir -p "$root"
for tag in v1.1.0 v2.0.0;do
 p="$root/example-$tag.parquet"
 if ! test -f "$p";then base64 -d "studies/3260/example-$tag.b64" > "$p";fi
done
test "$(git hash-object "$root/example-v1.1.0.parquet")" = c025304efa5c1975ddcf6bcad2e444fb4d842e40
test "$(git hash-object "$root/example-v2.0.0.parquet")" = 4925f9b04e337b7e66c7a5d868500757a38de823
sha256sum -c studies/3260/out/sources.sha256
target="$base/zs-geo-metadata3261";mkdir -p "$target"
verify(){ python - "$target" <<'PY'
import pathlib,json,hashlib,sys
p=pathlib.Path(sys.argv[1])
for r in json.load(open('studies/3261/out/result.json')):
 q=p/r['file'];assert q.is_file() and hashlib.sha256(q.read_bytes()).hexdigest()==r['wire_sha']
PY
}
if verify;then exit 0;fi
python studies/3261/producer.py "$root" "$target" > "$target/restore-manifest.json";cmp "$target/restore-manifest.json" studies/3261/out/result.json
verify
