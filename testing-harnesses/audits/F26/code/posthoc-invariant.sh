#!/bin/bash
# posthoc-invariant.sh OUTDIR DIFF...  (post-holdout analysis, not a holdout claim)
# For each mutant: the pin's top-level package files + the mutant, regenerated as eval-mutant.sh does, then
# f26q impact with -invariant "var rgEmbeddedSource,const rgProducerSource" -label-literals "func rgSourceDigest". Writes OUTDIR/NAME.txt (selection)
# and OUTDIR/NAME.json. Env: ENG, F26Q_INV, COVMAP, TESTS, OPAQUE.
set -u
out=$1; shift; mkdir -p "$out"
for diff in "$@"; do
	n=$(basename "$diff" .diff); w=$(mktemp -d /home/user/scratch/mutwt/ph-XXXX)
	find "$ENG" -maxdepth 1 -type f -exec cp {} "$w/" \;
	if ! patch -s -p1 -d "$w" < "$diff" > /dev/null 2>&1; then echo "$n APPLY_FAILED"; rm -rf "$w"; continue; fi
	if ! (cd "$w" && GOFLAGS=-p=1 nice -n 19 env ZEROS3_PRODUCER_UPDATE=1 go test -count=1 -run '^TestDF45ProducerIdentity$' . > "$out/$n.regen" 2>&1); then
		echo "$n REGEN_FAILED"; rm -rf "$w"; continue
	fi
	"$F26Q_INV" impact -base "$ENG" -head "$w" -covmap "$COVMAP" -tests "$TESTS" -opaque "$OPAQUE" \
		-invariant "var rgEmbeddedSource,const rgProducerSource" -label-literals "func rgSourceDigest" \
		-out "$out/$n.txt" -json "$out/$n.json" > /dev/null
	# the same binary without the options must reproduce the frozen selection eval-mutant.sh recorded
	"$F26Q_INV" impact -base "$ENG" -head "$w" -covmap "$COVMAP" -tests "$TESTS" -opaque "$OPAQUE" -out "$out/$n.default.txt" > /dev/null
	echo "$n $(grep -c . "$out/$n.txt") default $(grep -c . "$out/$n.default.txt")"; rm -rf "$w"
done
