#!/bin/bash
set -euo pipefail
mkdir -p mutants raw
for variant in equality membership duplicate; do
 p=mutants/$variant
 mkdir -p "$p"
 cp base/go.mod "$p/"
 cp code/{candidates_test.go,proof_test.go} "$p/"
 python3 - "$variant" density/zeros3.go "$p/zeros3.go" <<'PY'
from pathlib import Path
import sys
mode,source,target=sys.argv[1:]
s=Path(source).read_text()
mutable={
    "equality": ("if n > 1 && m.canUseDeltaBase(j, windowed)", "if n >= 1 && m.canUseDeltaBase(j, windowed)"),
    "membership": ("score[j]++\n\t\t\t}\n\t\t}\n\t\t// Any unseen", "score[j] += 0\n\t\t\t}\n\t\t}\n\t\t// Any unseen"),
    "duplicate": ("if history[i-1] >= history[i]", "if history[i-1] > history[i]"),
}[mode]
assert s.count(mutable[0])==1, mode
Path(target).write_text(s.replace(*mutable))
PY
 (cd "$p"; go test -c -o "../../tmp/mutant-$variant.test")
 if "tmp/mutant-$variant.test" -test.v -test.run "^TestLR33ProofEdges/$variant$" >"raw/mutation-$variant.txt" 2>&1; then
  echo "unexpected survivor: $variant"; exit 3
 fi
 grep -q "proof edge $variant got=" "raw/mutation-$variant.txt"
 grep "proof edge $variant got=" "raw/mutation-$variant.txt"
done
