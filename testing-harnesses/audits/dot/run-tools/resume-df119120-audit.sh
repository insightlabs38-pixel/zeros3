#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
test "$(git hash-object owner-df119120/upstream/zeros3.go)" = dc48b2fff2f3525a0684f5f6f88d0eee66e28d7a
(( $# > 0 ))
for s in "$@";do
 case "$s" in ma4562|ma4564|ma4566|ma4568|ma4570|ma4572|ma4574|ma4576|ma4578|ma4580|ma4582|ma4584|ma4586|ma4588|ma4590|ma4592|ma4594|ma4596|ma4598|ma4600|ma4602|ma4604|ma4606|ma4608|ma4610|ma4612|ma4614|ma4616|ma4618|ma4620|ma4622|ma4624|ma4626|ma4628|ma4630|ma4632|ma4634|ma4636|ma4638|ma4640|ma4642|ma4644|ma4646|ma4648|ma4650|ma4652|ma4654|ma4656|ma4658|ma4660|ma4662|ma4664|ma4666|ma4670|ma4672|ma4674|ma4676) ;; *) printf 'Unexpected stage: %s\n' "$s" >&2;exit 2;; esac
 test -f "$s/run.sh" && test ! -L "$s/run.sh"
done
python3 run-tools/check-df119120-guards.py "$@"
exec 8>resume-df103-current.lock
flock -n 8 || { echo "Another native stage owns the runner" >&2; exit 75; }
r=0
for s in "$@";do bash "$s/run.sh" || r=$?;done
exit "$r"
