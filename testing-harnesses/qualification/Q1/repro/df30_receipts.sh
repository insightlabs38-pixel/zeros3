#!/bin/bash
# Reproduces the DF29/DF30 receipt failures of testing-harnesses/deep-frontier/DF30/qualify.sh on a miniature suite,
# then runs the same scenarios through t1run. usage: df30_receipts.sh [WORKDIR]   (from the repository root)
# Bounded: every process sleeps at most 6 s; everything lives under WORKDIR.
set -u
ROOT=$(pwd); W=$(realpath -m "${1:-$(mktemp -d)}"); mkdir -p "$W"; cd "$W" || exit 2
QS=$ROOT/testing-harnesses/deep-frontier/DF30/qualify.sh
mk() { # mk DIR VARIANT: a module whose TestFlip fails while $W/flip exists; VARIANT changes the binary
  mkdir -p "$1"; printf 'module mini\n\ngo 1.21\n' > "$1/go.mod"; printf 'package main\n\nfunc main() {}\n' > "$1/zeros3.go"
  cat > "$1/m_test.go" <<GO
package main
import ("os"; "testing"; "time")
const variant = "$2"
func TestOK(t *testing.T) {}
func TestFlip(t *testing.T) { if _, err := os.Stat("$W/flip"); err == nil { t.Fatal("flip") } }
func TestSlow(t *testing.T) { time.Sleep(6 * time.Second); _ = variant }
GO
  (cd "$1" && go test -c -o "$W/$(basename "$1").test" .) || exit 2
}
mk mod1 one; mk mod2 two
say() { echo "== $*"; }
say "A. a failed partition is never retried: qualify.sh skips any existing .done"
touch flip; bash "$QS" "$W/mod1.test" A 3 1 >/dev/null 2>&1; rm -f flip
bash "$QS" "$W/mod1.test" A 3 1 | tail -1
grep -l 'fail=1' A/*.done | sed 's/^/   still failing from the first attempt: /'
say "B. receipts are not bound to a binary: a new binary inherits the old partitions"
bash "$QS" "$W/mod2.test" A 3 1 | tail -1; echo "   (mod2.test never ran; A/*.log are mod1's)"
say "C. an orphan of a killed run writes .done into the next run"
rm -rf C; setsid bash "$QS" "$W/mod1.test" C 1 1 > /dev/null 2>&1 & top=$!
sleep 2; kill -KILL $top 2>/dev/null; wait $top 2>/dev/null; sleep 0.5
pgrep -f "$W/mod1.test" >/dev/null && echo "   the killed run's mod1 worker is still alive"
rm -rf C; mkdir -p C        # the operator starts over in the same directory, now with mod2.test
sleep 6                     # meanwhile the orphan finishes and writes C/p00.done
bash "$QS" "$W/mod2.test" C 1 1 | tail -1
echo "   C/p00.done: $(cat C/p00.done) -- written by the orphan's mod1 run; mod2.test never ran"
pkill -f "$W/mod1.test" 2>/dev/null
say "t1run on the same scenarios"
T1=$W/t1run; (cd "$ROOT/testing-harnesses" && go build -o "$T1" ./harness/t1run) || exit 2
mkdir -p t1fix && cp mod1/* t1fix/
t1() { "$T1" -root "$W/t1fix" -cache "$W/t1cache" -costs /nonexistent -jobs 2 -evidence "$W/ev.json" "$@" 2>&1 | tail -1; python3 -c "
import json; e=json.load(open('$W/ev.json')); print('   exit', e['exit'], 'statuses', e['statuses'], 'fresh', e['fresh'], 'reused', e['reused'], 'bin', e['test_binary_sha256'][:12])"; }
say "A'. failure, then the condition is removed: the failed test runs again"
touch flip; t1 -run '^(TestOK|TestFlip)$'; rm -f flip; t1 -run '^(TestOK|TestFlip)$'
say "B'. a new binary reuses nothing"
cp mod2/m_test.go t1fix/; t1 -run '^(TestOK|TestFlip)$'
say "C'. the runner is SIGKILLed mid-run; the next run kills its leftovers and reruns only what did not finish"
( "$T1" -root "$W/t1fix" -cache "$W/t1cache" -costs /nonexistent -jobs 1 -run '^(TestOK|TestFlip|TestSlow)$' -batch 0 > /dev/null 2>&1 & echo $! > t1.pid; wait ) &
sleep 3; kill -KILL "$(cat t1.pid)"; sleep 0.5
pgrep -f "t1fix|normal-.*\.test" >/dev/null && echo "   test processes outlived the runner" || echo "   no test process outlived the killed runner (Pdeathsig)"
t1 -run '^(TestOK|TestFlip|TestSlow)$'
