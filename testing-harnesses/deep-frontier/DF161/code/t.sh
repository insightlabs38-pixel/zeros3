#!/bin/sh
# The focused set of DF161. usage: t.sh OUTDIR [race]; needs Go. Lanes run side by side, each writes OUTDIR/<lane>.
# Own cases; all of DF150 (its path operations were split, its commit stages the root beside the chunks); of the volumes,
# which share the publication, the crash and lifetime cases; the group case that serves trees beside maintenance.
cd "$(dirname "$0")/../../../.." || exit 1
out=$1; mkdir -p "$out"; go test -c -o "$out/t.bin" . || exit 1
own='TestDF161.*|FuzzDF161Requests'
near='TestDF140(VolumeCrashCuts|VolumeLifetimeRules|GraphFollowsVolumes|OnlineMaintenance)|TestDF149(CrashCuts|GenerationsAndMaintenance)|TestDF151GroupLifecycle|TestDF155GroupLifecycle'
lane() { n=$1; shift; /usr/bin/env "$@" > "$out/$n" 2>&1; echo "$n: exit $?, $(grep -c '^--- PASS' "$out/$n") pass, $(grep -c '^--- FAIL' "$out/$n") fail, $(grep -c '^--- SKIP' "$out/$n") skip"; }
lane own "$out/t.bin" -test.v -test.run "^($own)\$" &
lane df150 "$out/t.bin" -test.v -test.run '^(TestDF150.*|FuzzDF150Decoders)$' &
lane near "$out/t.bin" -test.v -test.run "^($near)\$" &
wait
lane retire-own ZEROS3_G1_RETIRE_ALL=1 "$out/t.bin" -test.v -test.run "^($own)\$" &
lane retire-near ZEROS3_G1_RETIRE_ALL=1 "$out/t.bin" -test.v -test.run '^(TestDF150(CrashCuts|Differential|Transports|BesideOptimizer)|TestDF151GroupLifecycle)$' &
wait
[ "$2" = race ] && { go test -race -c -o "$out/r.bin" . && lane race "$out/r.bin" -test.v -test.run '^TestDF161(Kernel(Together|Pinned|Script)|OwnGenerations|FailedPublish)$|^TestDF150(SharedHandles|CrashCuts)$'; }
true
