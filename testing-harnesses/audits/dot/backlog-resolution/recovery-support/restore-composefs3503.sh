#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780;d="$base/zs-composefs3503";mkdir -p "$d/objects"
bash recovery-support/restore-erofs-sparse3472.sh
if ! test -f "$base/zs-erofs3448/hybrid3495-holdout/large-sparse.bin";then
 f="$base/zs-erofs3448";mkdir -p "$f/hybrid3495-holdout";cp -a "$f/source/." "$f/hybrid3495-holdout/";cp --sparse=always "$f/sparse3472/source/sparse.bin" "$f/hybrid3495-holdout/large-sparse.bin";cp --reflink=auto "$f/source/repeat.bin" "$f/hybrid3495-holdout/repeat-copy.bin";touch -d @1610000000 "$f/hybrid3495-holdout/" "$f/hybrid3495-holdout/large-sparse.bin" "$f/hybrid3495-holdout/repeat-copy.bin"
fi
if ! test -x "$d/build/tools/mkcomposefs";then
 if ! test -f "$d/source.tar.gz";then curl -L --max-time 90 -fsS https://codeload.github.com/composefs/composefs/tar.gz/refs/tags/v1.0.8 -o "$d/source.tar.gz";fi
 echo "2b2b11f9a25744c82e9e12b098eefd0ab42d56ae6322634c15f966b3a64926ef  $d/source.tar.gz"|sha256sum -c -
 tar -xzf "$d/source.tar.gz" -C "$d"
 python -m pip install --no-deps --target "$d/build-deps" meson==1.7.2 ninja==1.11.1.4 --disable-pip-version-check
 export PYTHONPATH="$d/build-deps" PATH="$d/build-deps/bin:$PATH"
 python -m mesonbuild.mesonmain setup "$d/build" "$d/composefs-1.0.8" -Dman=disabled -Dfuse=disabled
 python -m mesonbuild.mesonmain compile -C "$d/build" mkcomposefs composefs-info composefs-dump -j2
fi
tool="$d/build/tools"
for tag in original holdout;do
 src="$base/zs-erofs3448/source";if test "$tag" = holdout;then src="$base/zs-erofs3448/hybrid3495-holdout";fi
 if ! test -f "$d/$tag-a.cfs";then "$tool/mkcomposefs" --threads=1 --user-xattrs --digest-store="$d/objects" --print-digest "$src" "$d/$tag-a.cfs" > "$d/$tag-digest-restore.txt";cmp "studies/3503/out/$tag-digest.txt" "$d/$tag-digest-restore.txt";fi
 "$tool/composefs-info" objects "$d/$tag-a.cfs" > "$d/$tag.objects"
 "$tool/composefs-info" --basedir="$d/objects" missing-objects "$d/$tag-a.cfs" > "$d/$tag.missing"
 test ! -s "$d/$tag.missing"
done
python - "$d" <<'PY'
import pathlib,json,hashlib,sys
d=pathlib.Path(sys.argv[1])
for row in json.load(open('studies/3506/out/result.json'))['rows']:
 p=d/(row['profile']+'-a.cfs');assert hashlib.sha256(p.read_bytes()).hexdigest()==row['metadata_sha']
PY
"$tool/composefs-info" dump "$d/original-a.cfs" > "$d/original.dump"
if ! test -f "$d/declared-links-a.cfs" || ! test -f "$d/declared-whiteout-a.cfs";then
 python studies/3508/producer.py "$base" > "$d/declared-replay.json"
 cmp studies/3508/out/result.json "$d/declared-replay.json"
fi
