#!/bin/bash
# Does not provision a computer, publish, or touch a source checkout.
set -euo pipefail
cd "$(dirname "$0")/.."
root="$PWD"
d=$(mktemp -d);trap 'rm -rf "$d"' EXIT
mkdir -p "$d"/{run-tools,ma3382/upstream,ma7001,ma7002,lr1}
ln -s "$root/ma3382/upstream/zeros3.go" "$d/ma3382/upstream/zeros3.go"
printf '#!/bin/bash\ntrue\n' >"$d/run-tools/bootstrap-df103-go.sh"
sed 's/^stages=.*/stages=(ma7001)/' run-tools/resume-df103-current.sh >"$d/run-tools/resume-df103-current.sh"
cat >"$d/ma7001/run.sh" <<'INNER'
#!/bin/bash
printf 'first\n' >> witness
sed -i 's/^stages=.*/stages=(ma7001 lr1 ma7002)/' run-tools/resume-df103-current.sh
printf '0\n' > ma7001/run.exit
INNER
cat >"$d/lr1/run.sh" <<'INNER'
#!/bin/bash
printf 'out of scope\n' >> witness
exit 1
INNER
cat >"$d/ma7002/run.sh" <<'INNER'
#!/bin/bash
printf 'appended\n' >> witness
printf '0\n' > ma7002/run.exit
INNER
(cd "$d"; bash run-tools/resume-df103-current.sh --run --df104105)
test "$(cat "$d/witness")" = $'first\nappended'
echo 'Exact: finished first, picked up one in-scope append, never replayed or ran the out-of-scope stage.'

rm -- "$d/ma7001/run.exit" "$d/ma7002/run.exit" "$d/witness"
sed 's/^stages=.*/stages=(ma7001)/' run-tools/resume-df103-current.sh >"$d/run-tools/resume-df103-current.sh"
cat >"$d/ma7001/run.sh" <<'INNER'
#!/bin/bash
printf 'failed-once\n' >> witness
sed -i 's/^stages=.*/stages=(ma7001 ma7001 ma7002)/' run-tools/resume-df103-current.sh
exit 1
INNER
if (cd "$d"; bash run-tools/resume-df103-current.sh --run --df104105);then
 echo "retained no failure status" >&2
 exit 1
fi
test "$(cat "$d/witness")" = $'failed-once\nappended'
echo 'Exact: failure stayed recorded, its duplicate did not rerun, and the independent append still ran.'

rm -- "$d/ma7002/run.exit" "$d/witness"
sed 's/^stages=.*/stages=(ma7001)/' run-tools/resume-df103-current.sh >"$d/run-tools/resume-df103-current.sh"
cat >"$d/ma7002/run.sh" <<'INNER'
#!/bin/bash
printf 'recovered\n' >> witness
printf '0\n' > ma7001/run.exit
printf '0\n' > ma7002/run.exit
INNER
result=$(cd "$d"; bash run-tools/resume-df103-current.sh --run --df104105)
grep -Fq 'Recovered during this run: ma7001' <<< "$result"
test "$(cat "$d/witness")" = $'failed-once\nrecovered'
echo 'Exact: explicit alias completed the old gate and cleared only the final unresolved status.'

rm -- "$d/ma7001/run.exit" "$d/ma7002/run.exit" "$d/witness"
sed 's/^stages=.*/stages=(ma7001 ma7002)/' run-tools/resume-df103-current.sh >"$d/run-tools/resume-df103-current.sh"
cat >"$d/ma7001/run.sh" <<'INNER'
#!/bin/bash
printf 'stamped but failed\n' >> witness
printf '0\n' > ma7001/run.exit
exit 42
INNER
if (cd "$d"; bash run-tools/resume-df103-current.sh --run --df104105);then
 echo "a success marker hid a hard process failure" >&2
 exit 1
fi
test "$(cat "$d/witness")" = $'stamped but failed\nrecovered'
echo 'Exact: an existing success marker did not hide a hard process error.'
