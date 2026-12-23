#!/bin/sh
# tests.sh TESTBIN: the focused selection of DF158, run from the repository root. Its own tests, the code-identity guard, and the named
# neighbours of what changed outside section 15n: bundle import (split into settle and publish), the in-place view, online export.
own='TestDF158(Archive|Bases|FromBundles|Damage|ImportConflicts|Online|Rows)'
near='TestDF151(BundlesInPlace|BundleRefusals|OnlineExport|Trees|GroupLifecycle|CLI)|TestDF145Bundles|TestDF140VolumeBundle|TestDF150Bundle|TestDF89DF90SnapshotBundleRestoreLifecycle|TestFB09MixedManifestsAndBundle|TestP1C_(MultipartCopyAndBundleRoundTripThroughSegments|BundleExportRefusesCorruptChunk)|TestRepBundleBackfillFullDeltaAndReuse'
for mode in normal retire; do
	for part in own near; do
		eval re=\$$part
		s=$(date +%s)
		if [ $mode = retire ]; then ZEROS3_G1_RETIRE_ALL=1 "$1" -test.v -test.run "^($re)\$" >"/tmp/df158-$part-$mode.log" 2>&1; else "$1" -test.v -test.run "^($re)\$" >"/tmp/df158-$part-$mode.log" 2>&1; fi
		e=$?
		f=/tmp/df158-$part-$mode.log
		echo "$part-$mode exit $e $(grep -c '^--- PASS' $f) pass $(grep -c '^--- FAIL' $f) fail $(grep -c '^--- SKIP' $f) skip $(($(date +%s) - s)) s"
		grep '^--- FAIL' $f
	done
done
grep -h '^--- PASS: TestDF158' /tmp/df158-own-normal.log
