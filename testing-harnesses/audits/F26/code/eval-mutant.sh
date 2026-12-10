#!/bin/bash
# eval-mutant.sh NAME DIFF OUTDIR
# Detection run for one mutant, as pre-registered in raw/prereg.json (with its amendment 1): a disposable copy of the engine work tree
# (pin + F26 test patch) gets the mutant; C1 (impact selection against the pin coverage map) runs first; only
# when C1 detects nothing does the complement run, to learn whether the incumbent root suite detects it.
# Env: ENG (pin + F26 test patch tree), F26Q, T1RUN, COVMAP, TESTS (all root tests), OPAQUE, CACHE.
set -u
IMPACT_FLAGS=${IMPACT_FLAGS:-}
IMPACT_FLAGS_ARR=()
[ "$IMPACT_FLAGS" = 1 ] && IMPACT_FLAGS_ARR=(-invariant "var rgEmbeddedSource,const rgProducerSource" -label-literals "func rgSourceDigest")
name=$1 diff=$2 out=$3
mkdir -p "$out"
work=$(mktemp -d /home/user/scratch/mutwt/XXXX)
trap 'rm -rf "$work"' EXIT
# copy only what the root suite reads: the package, testdata and the harness fixtures
tar -C "$ENG" --exclude=./.git --exclude=./testing-harnesses/audits --exclude='./testing-harnesses/deep-frontier/*/raw' -cf - . | tar -C "$work" -xf - ||
	{ echo -e "$name\tCOPY_FAILED" > "$out/result.tsv"; exit 1; }
git -C "$work" init -q 2>/dev/null
# amendment 5: the copy sees the engine's history through an alternates file, as the root lane does in a real
# checkout; tests that build historical binaries (git show <commit>:<file>) otherwise skip, and a strict run
# counts that skip as a failure in every suite (an environment artifact, not a detection)
echo "$(git -C "$ENG" rev-parse --path-format=absolute --git-common-dir)/objects" > "$work/.git/objects/info/alternates"
git -C "$work" add -A >/dev/null 2>&1
git -C "$work" -c user.name=f26 -c user.email=f26@invalid -c commit.gpgsign=false commit -qm pin >/dev/null 2>&1
if ! patch -s -p1 -d "$work" < "$diff" >"$out/apply.txt" 2>&1; then
	echo -e "$name\tAPPLY_FAILED" > "$out/result.tsv"; exit 0
fi
if ! (cd "$work" && go vet . >"$out/vet.txt" 2>&1); then
	echo -e "$name\tDOES_NOT_COMPILE" > "$out/result.tsv"; exit 0
fi
# as a developer's commit would: regenerate the producer table and source digest (go generate step of DF45/DF50),
# so tests that only check that the generated table matches the source do not fail trivially on every edit
if ! (cd "$work" && ZEROS3_PRODUCER_UPDATE=1 go test -count=1 -run '^TestDF45ProducerIdentity$' . >"$out/regen.txt" 2>&1); then
	echo -e "$name\tREGEN_FAILED" > "$out/result.tsv"; exit 0
fi
# IMPACT_FLAGS (amendment 6, holdout 2 only): extra selector options; empty reproduces the frozen C1
"$F26Q" impact ${IMPACT_FLAGS:+"${IMPACT_FLAGS_ARR[@]}"} -base "$ENG" -head "$work" -covmap "$COVMAP" -tests "$TESTS" -opaque "$OPAQUE" \
	-out "$out/c1.txt" -json "$out/impact.json" > /dev/null
nsel=$(grep -c . "$out/c1.txt" || true)
run() { # run LIST TAG
	if [ ! -s "$1" ]; then echo "0 0 0 - 0"; return; fi
	(cd "$work" && exec "$T1RUN" -mode normal -strict -root "$work" -cache "$CACHE" -tests "$1" -evidence "$out/$2-ev.json" \
		-summary "$out/$2.tsv" > "$out/$2.log" 2>&1) &
	local pid=$! t0=$SECONDS capped=0
	# amendment 4 (raw/prereg.json): a run past CAP seconds that has already failed or timed out a test is
	# interrupted; the detection stands, its cost is a lower bound (capped=1)
	while kill -0 $pid 2>/dev/null; do
		sleep 20
		if [ $capped = 0 ] && [ $((SECONDS - t0)) -ge "${CAP:-2700}" ] && grep -qE '^(FAIL|TIMEOUT)[[:space:]]' "$out/$2.log"; then
			kill -TERM $pid; capped=1
		fi
	done
	wait $pid
	python3 -I - "$out/$2-ev.json" $capped <<'EOF'
import json,sys
ev=json.load(open(sys.argv[1]))
fails=set(ev.get('failed') or [])
if sys.argv[2] == '1':  # interrupted by the cap: tests it canceled or never started are not detections
    cut={r['test'] for r in ev.get('results') or [] if r.get('status') in ('canceled','notrun')}
    fails-=cut
fails=sorted(fails)
print(len(fails), round(ev.get('process_cpu_seconds',0)), round(ev.get('wall_seconds',0)), ",".join(fails[:5]) or "-", sys.argv[2])
EOF
}
read c1f c1cpu c1wall c1which c1cap < <(run "$out/c1.txt" c1)
compf=- compcpu=0 compwall=0 compwhich=- compcap=0
if [ "$c1f" = 0 ]; then
	comm -23 <(sort "$TESTS") <(sort "$out/c1.txt") > "$out/complement.txt"
	read compf compcpu compwall compwhich compcap < <(run "$out/complement.txt" comp)
fi
verdict=UNDETECTED
if [ "$c1f" != 0 ]; then verdict=BOTH; elif [ "$compf" != - ] && [ "$compf" != 0 ]; then verdict=C1_MISS; fi
echo -e "$name\t$verdict\tc1_selected=$nsel\tc1_fail=$c1f\tc1_cpu=$c1cpu\tc1_wall=$c1wall\tc1_fails=$c1which\tc1_capped=$c1cap\tcomp_fail=$compf\tcomp_cpu=$compcpu\tcomp_wall=$compwall\tcomp_fails=$compwhich\tcomp_capped=$compcap" > "$out/result.tsv"
cat "$out/result.tsv"
