#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
mode=$1
dest=${2:-$base}
case "$mode" in
 3490|3780)
  if test "$mode" = 3490;then name=zs-training3490-a;else name=zs-training3780-a;fi
  pin="studies/$mode/out/producer.json"
  # Missing files may be recovered; differing existing files must not be
  # silently overwritten. Regenerate only in private scratch if necessary.
  missing=$(python - "$dest/$name" "$pin" <<'PY'
import hashlib,json,pathlib,sys
base=pathlib.Path(sys.argv[1]);pins=json.load(open(sys.argv[2]));missing=0
for p in pins:
 f=base/f"{p['seed']}-{p['cut']}"/'state.safetensors'
 if not f.exists():missing+=1;continue
 b=f.read_bytes();assert len(b)==p['bytes'] and hashlib.sha256(b).hexdigest()==p['sha256'],str(f)
print(missing)
PY
)
  if test "$missing" != 0;then
   w=$(mktemp -d "$base/zs-native-stage-tmp/training-recovery.XXXXXX");trap 'rm -rf "$w"' EXIT
   PYTHONPATH="$base/zs-train3490-deps" OPENBLAS_NUM_THREADS=1 OMP_NUM_THREADS=1 python "studies/$mode/producer.py" "$w/generated" >"$w/producer.json"
   cmp "$pin" "$w/producer.json"
   python - "$dest/$name" "$pin" "$w/generated" <<'PY'
import hashlib,json,pathlib,sys
base=pathlib.Path(sys.argv[1]);pins=json.load(open(sys.argv[2]));fresh=pathlib.Path(sys.argv[3])
for p in pins:
 rel=pathlib.Path(f"{p['seed']}-{p['cut']}")/'state.safetensors';f=base/rel;v=(fresh/rel).read_bytes()
 assert len(v)==p['bytes'] and hashlib.sha256(v).hexdigest()==p['sha256']
 if f.exists():assert f.read_bytes()==v
 else:
  f.parent.mkdir(parents=True,exist_ok=True)
  with f.open('xb') as out:out.write(v)
PY
  fi
  python - "$dest/$name" "$pin" <<'PY'
import hashlib,json,pathlib,sys
base=pathlib.Path(sys.argv[1]);pins=json.load(open(sys.argv[2]))
for p in pins:
 f=base/f"{p['seed']}-{p['cut']}"/'state.safetensors'
 b=f.read_bytes();assert len(b)==p['bytes'] and hashlib.sha256(b).hexdigest()==p['sha256'],str(f)
print('exact training input files',len(pins))
PY
 ;;
 3747)
  python studies/3747/restore.py studies/3747/out/producer.json "$dest/zs-wal3747" studies/3747/fixture
  ;;
 *) echo "unsupported recorded fixture family" >&2;exit 2;;
esac
