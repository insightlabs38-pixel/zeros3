#!/usr/bin/env bash
# t.sh OUT: DF165's focused tests on the current tree. Existing tests chosen: every one that fills, damages, bounds or closes the disk
# cache, reads through it after an offload, or rewrites and collects remote objects (retirement and offload changed).
cd "$(dirname "$0")/../../../.."; O=$1; T=$(mktemp -d)
OWN='DF165'
NEAR='^(TestDF23DiskCache.*|TestDF23RemoteSpan(Raw|Faults|Blocked)|TestDF55DeepVerify.*|TestDF80.*|TestDF88(Close.*|Settle.*|WarmRestart.*)|TestDF98CloseDuringHedge|TestF12(RemoteDisk.*|CloseReleases.*)|TestDF118(Economic|Online|RetireGrace).*|TestDF31(RemoteCompaction|SharedOpener.*|OffloadCuts)|TestDF22Remote(OffloadReadRecallCollect|RetireThroughGC)|TestDF72IncompressibleSampledOnce|TestDF38OnlineMaintenanceCollect)$'
go test -c -o $T/n . & go test -race -c -o $T/r . & wait
lane() { local n=$1 b=$2; shift 2; s=$(date +%s); (cd $PWD; timeout 900 $T/$b -test.v -test.timeout 15m "$@") >$T/$n.log 2>&1; rc=$?
  echo "== $n: exit $rc, $(grep -c '^--- PASS' $T/$n.log) pass, $(grep -c '^--- FAIL' $T/$n.log) fail, $(grep -c '^--- SKIP' $T/$n.log) skip, $(($(date +%s)-s)) s, data races $(grep -c 'DATA RACE' $T/$n.log)" >$T/$n.out
  grep -E '^--- ' $T/$n.log | sed 's/^--- //' | tr '\n' ' ' | fold -sw 160 >>$T/$n.out; echo >>$T/$n.out; grep -A6 -E '^\s*--- FAIL|panic:' $T/$n.log | head -30 >>$T/$n.out; }
lane own n -test.run "$OWN"; lane near n -test.run "$NEAR"
export ZEROS3_G1_RETIRE_ALL=1; lane retire-own n -test.run "$OWN"; lane retire-near n -test.run "$NEAR"; unset ZEROS3_G1_RETIRE_ALL
lane race r -test.run "$OWN|^TestDF88Close|^TestDF80DiskCache|^TestF12RemoteDisk"
{ echo "Engine zeros3.go $(git hash-object zeros3.go), tests zeros3_df165_test.go $(git hash-object zeros3_df165_test.go). code/t.sh; retire = ZEROS3_G1_RETIRE_ALL=1."; cat $T/{own,near,retire-own,retire-near,race}.out; } >$O; rm -rf $T
