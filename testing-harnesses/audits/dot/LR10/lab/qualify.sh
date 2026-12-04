set -euo pipefail
root=$(realpath "$1")
go=$(realpath "$2")
dir=$(cd "$(dirname "$0")" && pwd)
cd "$root"
test "$(git rev-parse HEAD)" = 923d85ad260e35c603cdb0a66255267dc7682605
# The shell test selector is added only to the disposable research engine,
# after the signed performance runs. It defaults to the incumbent.
python3 - <<'PY'
from pathlib import Path
p=Path('zeros3.go');s=p.read_text()
a='pol.Apply = true\n\treturn &optSched{pol: pol, settle: settle,'
b='pol.Apply = true\n mode,_:=strconv.ParseUint(os.Getenv("LR10_RUN_NATIVE_MODE"),10,8)\n\treturn &optSched{lr10Mode:uint8(mode),pol: pol, settle: settle,'
assert s.count(a)==1
p.write_text(s.replace(a,b,1))
PY
export GOMAXPROCS=4
for arm in 0 1 2 3; do
 LR10_RUN_NATIVE_MODE=$arm "$go" test -count=1 -timeout=4m -v -run '^TestDF27(SchedulerRules|KeptRecordDepth|OnlineOptimizeChurn|ShutdownDuringSlice)$' . > "$dir/native-$arm.log"
done
LR10_SIGNED_FAST=1 LR10_RUN_NATIVE_MODE=1 "$go" test -race -count=2 -timeout=4m -v -run '^Test(LR10(Boundary|Signed)|DF27(SchedulerRules|ShutdownDuringSlice))$' . > "$dir/race.log"
