#!/usr/bin/env bash
# Run only explicitly named experimental stages after restoring the pinned owner.
set -euo pipefail
cd "$(dirname "$0")/.."
test "$(git hash-object owner-df117118/upstream/zeros3.go)" = b63eed58c66386e6246ed503663f5459e3a4c486
(( $# > 0 ))
for s in "$@";do
 case "$s" in ma4364|ma4366|ma4368|ma4370|ma4372|ma4374|ma4376|ma4378|ma4380|ma4382|ma4384|ma4386|ma4388|ma4390|ma4392|ma4394|ma4396|ma4398|ma4400|ma4402|ma4404|ma4406|ma4408|ma4410|ma4412|ma4414|ma4416|ma4418|ma4420|ma4422|ma4424|ma4426|ma4428|ma4430|ma4432|ma4434|ma4436|ma4438|ma4440|ma4442|ma4444|ma4446|ma4448|ma4450|ma4452|ma4454|ma4456|ma4458|ma4460|ma4462|ma4464|ma4466|ma4468|ma4470|ma4472|ma4474|ma4476|ma4478|ma4480|ma4482|ma4484|ma4486|ma4488|ma4490|ma4492|ma4494|ma4496|ma4500|ma4502|ma4504|ma4506|ma4508|ma4510|ma4512|ma4514|ma4516|ma4518|ma4520|ma4522|ma4524|ma4526|ma4528|ma4530|ma4532|ma4534|ma4536|ma4538|ma4540|ma4542|ma4544|ma4546|ma4548|ma4550|ma4552|ma4554|ma4556|ma4558|ma4560) ;; *) printf 'Unexpected stage: %s\n' "$s" >&2;exit 2;; esac
 test -f "$s/run.sh" && test ! -L "$s/run.sh"
done
exec 8>resume-df103-current.lock
flock -n 8 || { echo 'Another stage owns native work; do not duplicate.' >&2;exit 75; }
r=0
for s in "$@";do
 if test -f "$s/run.exit";then
  if test "$(cat "$s/run.exit")" != 0;then r=1;continue;fi
  ok=1
  for p in focus race;do
   f="$s/raw/$p.log";m="$f.$p.sha256"
   if ! test -f "$f" || ! test -f "$m" ||
      test "$(sha256sum "$f"|cut -d' ' -f1)" != "$(awk '{print $2}' "$m")";then ok=0;fi
  done
  if ((ok));then printf 'KEEP %s\n' "$s";else printf 'RESTORE receipts for %s; not rerunning\n' "$s" >&2;r=1;fi
 elif ! bash "$s/run.sh";then
  r=1
 fi
done
exit "$r"
