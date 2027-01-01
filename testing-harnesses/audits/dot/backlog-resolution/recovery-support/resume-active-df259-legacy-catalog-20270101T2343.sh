#!/usr/bin/env bash
# Only after confirmed loss of the previous native queue's command sessions.
set -euo pipefail
r=$(realpath "$(dirname "$0")/..");cd "$r"
[[ ${1:-} == --after-confirmed-session-loss ]] || { echo "Only run after verified session loss"; exit 2; }
exec 8>/tmp/zs-restore-coordinator-0404.lock;flock -n 8 || exit 75
if ! flock -n /tmp/native-stage-0329.lock true;then echo "Native worker already active";exit 75;fi
base=/workspace/scratch/59970b1bf780
if [[ -L /tmp/zs-resume ]];then [[ "$(realpath /tmp/zs-resume)" == "$r" ]] || { echo "Existing recovery path differs"; exit 75; }; elif [[ ! -e /tmp/zs-resume ]];then ln -s "$r" /tmp/zs-resume;fi
toolchain="$base/zs-dot.xdz0Ui/toolchain"
catalog="${5:-recovery-support/active-source-catalog-20270101T2343.json}"
if [[ -n ${3:-} ]];then python recovery-support/restore-active-source-20270101T0940.py --revision "$3" --catalog "$catalog" || echo "Partial source restore; remaining stages validate their own inputs";fi
blocked=" "
if [[ -n ${4:-} ]];then
 outcome=$(mktemp /tmp/zs-restored-outcomes.XXXXXX)
 if ! python recovery-support/restore-active-outcomes-20270101T2252.py --revision "$4" --catalog "$catalog" >"$outcome";then
  echo "Outcome recovery could not enumerate verified receipts; retain old work";rm -f "$outcome";exit 75
 fi
 cat "$outcome"
 blocked=$(python - "$outcome" <<'PYB'
import json,sys
r=[json.loads(l) for l in open(sys.argv[1])]
print(" "+" ".join(str(x["study"])for x in r if x.get("blocked"))+" ")
PYB
 )
 rm -f "$outcome"
fi
# Use exact durable archives not a new PyPI API snapshot. Ref can be a
# verified immutable commit containing the archived fixture paths.
python recovery-support/restore-active-fixtures-20270101T0935.py --revision "${2:-audit/dot}" --toolchain "$toolchain" || echo "Some exact fixture recovery failed; unrelated stages may still run"
python recovery-support/verify-frozen-pypi-sqlite-20270101T0935.py || echo "Frozen PyPI/SQLite reconstruction not complete; fixture-dependent runners validate exact input"
export PATH="$toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-dec31-gocache TMPDIR=/tmp/zs-native-stage-dec31 GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35
mkdir -p "$GOCACHE" "$TMPDIR"
test "$("$toolchain/go/bin/go" version)" = "go version go1.27.0 linux/amd64" || exit 75
# Current active singles span five immutable owner revisions. Do not
# depend on a previously attached computer's engine file.
python - <<'PYOWN'
import pathlib,hashlib,urllib.request,tempfile,os
pins=[
 ('owner247','9df15d5785cf8b538df4eba2d986efd1df62c1fb','022cfe98d3b9732637255e36028201648bcdcb7b','0a54d87fa3bde61e7b47e7896390547c151665c425f1c86a0a5781a386ad30b9'),
 ('owner251','7498f738db0ae013e84d3e32864b54b44660912d','c6317f4abacfed766782500b29789913bf1ebf07','fe52c5a3770d51fdefb808aeb18a7dd10b1547a103d59877e0af5833fbe23ea4'),
 ('owner255','f8d58d95c803363251259869a1a9f7b46f3cb175','462a6a2a1081b2d4a6efb59c471ce350b54cba07','68e7f5627bd82a19cd3b9a24d139a034b066076ed5f5d1816d847aa5ab9584f1'),
 ('owner259','9f0f38aced86379b42679a17ed013d0561de3b79','d73fae9053e9de0fa35dbe0f09625b228c1411e1','1fa7a834dc1f0efcc67ce6dafde2d5472fd407f0e95d89e05fd421b46f013f49'),
 ('owner235','b811b52aa4a26b1c205571c9ff08f15621f937ce','1baf52aba7b0f17a40d9b176629462465becff13','f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69')]
for name,rev,git,sha in pins:
 p=pathlib.Path(name)/'zeros3.go'
 def check(b):
  return hashlib.sha256(b).hexdigest()==sha and hashlib.sha1(b'blob '+str(len(b)).encode()+b'\0'+b).hexdigest()==git
 if p.exists():
  if not check(p.read_bytes()):print('OWNER MISMATCH PRESERVED',name);continue
  print('owner exact present',name);continue
 try:
  url=f'https://raw.githubusercontent.com/insightlabs38-pixel/zeros3/{rev}/zeros3.go'
  with urllib.request.urlopen(url,timeout=120) as f:b=f.read()
  assert check(b),name
  p.parent.mkdir(parents=True,exist_ok=True)
  with tempfile.NamedTemporaryFile(dir=p.parent,delete=False) as f:f.write(b);f.flush();os.fsync(f.fileno());tmp=pathlib.Path(f.name)
  if p.exists():tmp.unlink();assert check(p.read_bytes())
  else:os.replace(tmp,p)
  print('owner exact recovered',name)
 except Exception as e:print('OWNER RECOVERY FAILED; dependent runner validates',name,e)
PYOWN
# Exact current Go toolchain, kept separate from the frozen source fixture tools.
tool=/tmp/zs-go1275
if [[ ! -x "$tool/go/bin/go" ]];then
 mkdir -p "$tool";z=$(mktemp /tmp/go1275.recover.XXXXXX.tar.gz)
 if curl --fail --location --retry 2 --max-time 180 -sS https://go.dev/dl/go1.27.5.linux-amd64.tar.gz -o "$z" && printf '174b28eaedab04ef98bf14ee72d24122d14f66fcde618c76028b61d9f88fff91  %s\n' "$z"|sha256sum -c - && test "$(stat -c%s "$z")" = 70771336;then tar -xzf "$z" -C "$tool";fi
 rm -f "$z"
fi
if [[ -x "$tool/go/bin/go" ]];then "$tool/go/bin/go" version;fi
pyarrow_ok=0
if python -c 'import pyarrow;assert pyarrow.__version__=="25.0.1"';then pyarrow_ok=1
else
 if python -m pip install --no-cache-dir --target /tmp/zs-pyarrow2501 pyarrow==25.0.1 && PYTHONPATH="/tmp/zs-pyarrow2501" python -c 'import pyarrow;assert pyarrow.__version__=="25.0.1"';then
  export PYTHONPATH="/tmp/zs-pyarrow2501${PYTHONPATH:+:$PYTHONPATH}"
  pyarrow_ok=1
 fi
fi
zstd_ok=0;if zstd --version | grep -q 'v1.5.7';then zstd_ok=1;fi
python recovery-support/check-active-catalog-20270101T2252.py "$catalog" --structure-only || { echo "Active source/runner catalog mapping incomplete";exit 75; }
mapfile -t runners < <(python - "$catalog" <<'PYR'
import json,re,sys
m=json.load(open(sys.argv[1]))
for r in m["runners"]:
    assert re.fullmatch(r"run-[0-9]+-[a-z0-9-]+\.sh",r),r
    print(r)
PYR
)
[[ ${#runners[@]} -gt 0 ]] || exit 75
for script in "${runners[@]}";do
 id=${script#run-};id=${id%%-*};if [[ "$blocked" == *" $id "* ]];then echo "Defer $script; exact previous outcome requires repair";continue;fi
 if [[ ( "$script" == run-5140-* || "$script" == run-5151-* || "$script" == run-5167-* || "$script" == run-5183-* || "$script" == run-5188-* ) && "$pyarrow_ok" != 1 ]];then echo "Defer $script until pinned PyArrow is available";continue;fi
 if [[ "$script" == run-5142-* && "$zstd_ok" != 1 ]];then echo "Defer $script until pinned Zstd1.5.7 is available";continue;fi
 echo "Resume $script";set +e;bash "recovery-support/$script";rc=$?;set -e;echo "Result $script $rc"
done
