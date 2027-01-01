#!/usr/bin/env bash
# Reproduce fresh genuine Java metadata; random producer UUID/time are allowed.
# Never overwrite frozen verified fixture evidence. Caller supplies NEW output dir.
set -euo pipefail
r=$(realpath "$(dirname "$0")/..");cd "$r"
[[ $# == 2 && ( "$1" == 5195 || "$1" == 5196 ) ]] || { echo 'usage: reproduce-5195-5196-java-iceberg.sh 5195|5196 NEW_OUTPUT_DIR';exit 2; }
caseid=$1;out=$(realpath -m "$2");[[ ! -e "$out" ]] || { echo 'output directory must not exist';exit 2; };mkdir -p "$out"
work=$(mktemp -d /tmp/zs-java-reproduce.XXXXXX);trap 'rm -rf "$work"' EXIT
python - "$work" <<'PY'
import json,hashlib,urllib.request,pathlib,sys
w=pathlib.Path(sys.argv[1])
for x in json.loads(pathlib.Path('studies/5195/out/java-artifact-pin.json').read_text()):
 b=urllib.request.urlopen(x['url'],timeout=90).read();assert len(b)==x['bytes'] and hashlib.sha256(b).hexdigest()==x['sha256'] and hashlib.sha512(b).hexdigest()==x['sha512'];(w/x['name']).write_bytes(b)
PY
sha256sum -c studies/5072/out/inputs.sha256 >/dev/null
source=studies/5195/Produce.java;[[ "$caseid" == 5195 ]] || source=studies/5196/ProduceBranch.java
java --class-path "$work/iceberg.jar:$work/slf4j.jar" "$source" "$r/fixtures/impala5072/iceberg_v3_row_lineage/data" "$out/fixture" >"$out/java-scan.tsv" 2>"$out/java-error.txt"
# The verifier takes a separately supplied Java scan TSV for fresh replay.
PYTHONPATH="${PYTHONPATH:-/tmp/zs-fastavro5053}" python "studies/$caseid/verify.py" "$out/fixture" "$out/java-scan.tsv" >"$out/verify.jsonl"
