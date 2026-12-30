#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PYTHONDONTWRITEBYTECODE=1 PYTHONPATH="$base/zs-cbor4165/vendor"
bash studies/4165/oracle.sh "$base/zs-cbor4165"
bash studies/4165/acquire.sh "$base/zs-cbor4165"
(cd "$base/zs-cbor4165";sha256sum -c /tmp/zs-resume/studies/4165/out/source.sha256)
bash studies/4147/acquire.sh "$base/zs-gltf4147"
set +e
python studies/4165/producer.py "$base/zs-cbor4165" "$base/zs-gltf4147" "$base/zs-cbor4165/generated" >studies/4165/out/fixture-manifest.json 2>studies/4165/out/error.txt
x=$?;set -e;echo "$x" >studies/4165/out/qualification.exit;exit "$x"
