#!/bin/bash
# eval-mutant.sh NAME DIFF OUTDIR
# Detection run for one mutant, as pre-registered in raw/prereg.json (with its amendment 1): a disposable copy of the engine work tree
# (pin + F26 test patch) gets the mutant; C1 (impact selection against the pin coverage map) runs first; only
# when C1 detects nothing does the complement run, to learn whether the incumbent root suite detects it.
# Env: ENG (pin + F26 test patch tree), F26Q, T1RUN, COVMAP, TESTS (all root tests), OPAQUE, CACHE.
set -u
name=$1 diff=$2 out=$3
mkdir -p "$out"
work=$(mktemp -d /home/user/scratch/mutwt/XXXX)
trap 'rm -rf "$work"' EXIT
# copy only what the root suite reads: the package, testdata and the harness fixtures
tar -C "$ENG" --exclude=./.git --exclude=./testing-harnesses/audits --exclude='./testing-harnesses/deep-frontier/*/raw' -cf - . | tar -C "$work" -xf - ||
	{ echo -e "$name\tCOPY_FAILED" > "$out/result.tsv"; exit 1; }
git -C "$work" init -q 2>/dev/null; git -C "$work" add -A >/dev/null 2>&1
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
"$F26Q" impact -base "$ENG" -head "$work" -covmap "$COVMAP" -tests "$TESTS" -opaque "$OPAQUE" \
	-out "$out/c1.txt" -json "$out/impact.json" > /dev/null
nsel=$(grep -c . "$out/c1.txt" || true)
run() { # run LIST TAG
	if [ ! -s "$1" ]; then echo "0 0 0 0"; return; fi
	(cd "$work" && "$T1RUN" -mode normal -strict -root "$work" -cache "$CACHE" -tests "$1" -evidence "$out/$2-ev.json" \
		-summary "$out/$2.tsv" > "$out/$2.log" 2>&1)
	python3 -I - "$out/$2-ev.json" <<'EOF'
import json,sys
ev=json.load(open(sys.argv[1]))
fails=sorted(set(ev.get('failed') or []))
print(len(fails), round(ev.get('process_cpu_seconds',0)), round(ev.get('wall_seconds',0)), ",".join(fails[:5]) or "-")
EOF
}
read c1f c1cpu c1wall c1which < <(run "$out/c1.txt" c1)
compf=- compcpu=0 compwall=0 compwhich=-
if [ "$c1f" = 0 ]; then
	comm -23 <(sort "$TESTS") <(sort "$out/c1.txt") > "$out/complement.txt"
	read compf compcpu compwall compwhich < <(run "$out/complement.txt" comp)
fi
verdict=UNDETECTED
if [ "$c1f" != 0 ]; then verdict=BOTH; elif [ "$compf" != - ] && [ "$compf" != 0 ]; then verdict=C1_MISS; fi
echo -e "$name\t$verdict\tc1_selected=$nsel\tc1_fail=$c1f\tc1_cpu=$c1cpu\tc1_wall=$c1wall\tc1_fails=$c1which\tcomp_fail=$compf\tcomp_cpu=$compcpu\tcomp_wall=$compwall\tcomp_fails=$compwhich" > "$out/result.tsv"
cat "$out/result.tsv"
