#!/bin/bash
set -euo pipefail
root="${AUDIT_ROOT:?}";h="${REF:?}"
[[ "$h" =~ ^[0-9a-f]{40}$ ]]
cd "${1:?}"
test ! -e run-tools/recover-df9798.py
base=https://raw.githubusercontent.com/insightlabs38-pixel/zeros3/$h/testing-harnesses/audits/dot
for f in run-tools/recover-df9798.py recovery-pack-audit/df9798-minimum.json recovery-pack-audit/queue-inputs.json;do
  mkdir -p "$(dirname "$f")"
  curl -fsSL --retry 2 --max-time 30 "$base/$f" -o "$f"
  test "$(git hash-object "$f")" = "$(git hash-object "$root/$f")"
done
printf 'Attested immutable integrated audit checkpoint: %s\n' "$h"
args=(--overlay recovery-pack-audit/queue-inputs.json --overlay-ref "$h" --df104105-only --workers 8)
python3 run-tools/recover-df9798.py "${args[@]}"
python3 run-tools/recover-df9798.py "${args[@]}" --check-only
test "$(cat ma3382/run.exit)" = 0
test ! -e ma3335/upstream/zeros3.go && test ! -e ma3382/upstream/zeros3.go
python3 ma3382/hydrate.py
test "$(git hash-object ma3382/upstream/zeros3.go)" = 379e2843c58b26c3a97af3799f458a923bb302ab
bash run-tools/resume-df103-current.sh --status --df104105
test ! -e ma3335/upstream/zeros3.go
echo 'MA3404 exact: current runtime resume and source from cold; no Go tests replayed'
