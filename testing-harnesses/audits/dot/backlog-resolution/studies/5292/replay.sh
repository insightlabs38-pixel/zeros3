#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"
if [[ ! -d /tmp/zs-netcdf5292-py ]];then
 python -m pip download --no-deps --only-binary=:all: --dest /tmp/zs-netcdf5292-wheels netCDF4==1.7.6 cftime==1.6.7
 sha256sum -c out/wheels.sha256
 python -m pip install --no-index --no-deps --target /tmp/zs-netcdf5292-py /tmp/zs-netcdf5292-wheels/*.whl
fi
export PYTHONPATH="/tmp/zs-netcdf5292-py${PYTHONPATH:+:$PYTHONPATH}"
python acquire.py >/tmp/cdf5292-acquire.json
p=$(mktemp);trap 'rm -f -- "$p"' EXIT
cp out/produced.json "$p";python produce.py;cmp "$p" out/produced.json
python reference.py
python - <<'PY'
import pathlib,gzip,hashlib
p=pathlib.Path('out/oracle.json');assert p.read_bytes()==gzip.decompress(p.with_suffix('.json.gz').read_bytes());print('exact oracle',hashlib.sha256(p.read_bytes()).hexdigest())
PY
