#!/bin/bash
set -euo pipefail
root="${AUDIT_ROOT:?}";h="${REF:?}"
test "${#h}" = 40
cd "${1:?}"
base=https://raw.githubusercontent.com/insightlabs38-pixel/zeros3/$h/testing-harnesses/audits/dot
for f in run-tools/recover-df9798.py recovery-pack-audit/df9798-minimum.json recovery-pack-audit/queue-inputs.json;do
  mkdir -p "$(dirname "$f")"
  curl -fsSL --retry 2 --max-time 30 "$base/$f" -o "$f"
  test "$(git hash-object "$f")" = "$(git hash-object "$root/$f")"
done
printf 'Attested immutable audit/dot input: %s\n' "$h"
python3 run-tools/recover-df9798.py --overlay recovery-pack-audit/queue-inputs.json --overlay-ref "$h" --df103-only --workers 8
python3 run-tools/recover-df9798.py --overlay recovery-pack-audit/queue-inputs.json --overlay-ref "$h" --df103-only --check-only --workers 8
bash run-tools/resume-df103-current.sh --status
test "$(cat ma3382/run.exit)" = 0
test "$(cat ma3388/run.exit)" = 0
