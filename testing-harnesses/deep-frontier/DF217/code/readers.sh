#!/bin/sh
# Independent readers on the final engine: zarr-python's arrays through random writes (edits.py, 5 seeds of 25), and levels of
# both methods recomputed by numpy from the levels above (pyr.py). Run in an empty directory: readers.sh ZEROS3 PYTHON CODEDIR
Z=$1; PY=$2; C=$3; set -e
$PY $C/mk.py src > /dev/null
for seed in 1 2 3 4 5; do
  T=$($Z array import -store st$seed src | $PY -c 'import json,sys; print(json.load(sys.stdin)["tree"])')
  echo "edits seed $seed: $($PY $C/edits.py $Z st$seed $T src $seed 25 | tail -1)"
done
for m in stride mean; do for dt in float32 int16 uint64; do
  $PY - $dt <<'P'
import json, sys, numpy as np
d = sys.argv[1]; rng = np.random.default_rng(5)
x = (rng.standard_normal((300, 213)) * 1000).astype(d) if d != "uint64" else rng.integers(0, 2**64 - 1, (300, 213), dtype=np.uint64)
np.save("x.npy", x); json.dump({"zarr_format": 3, "node_type": "group", "attributes": {}}, open("g.json", "w"))
json.dump({"zarr_format": 3, "node_type": "array", "shape": [300, 213], "data_type": d, "chunk_grid": {"name": "regular", "configuration": {"chunk_shape": [64, 64]}},
  "chunk_key_encoding": {"name": "default"}, "fill_value": 0, "codecs": [{"name": "bytes", "configuration": {"endian": "little"}}, {"name": "zstd", "configuration": {"level": 0, "checksum": True}}]}, open("a.json", "w"))
P
  S=p-$m-$dt
  T=$($Z array define -store $S -new - img g.json | $PY -c 'import json,sys; print(json.load(sys.stdin)["tree"])')
  $Z array define -store $S $T img/0 a.json > /dev/null; $Z array write -store $S -npy $T img/0 x.npy > /dev/null
  $Z array pyramid -store $S -levels 3 -method $m $T img > /dev/null
  echo "pyramid $m $dt: $($PY $C/pyr.py $Z $S $T $m | sed 's/ scale.*//')"
done; done
