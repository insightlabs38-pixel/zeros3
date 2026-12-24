#!/bin/bash
# shards.sh <test binary> <dir to run in> <tag> [resident bound]
B=$1; cd $2; [ -n "$4" ] && export ZEROS3_LOCATOR_RESIDENT=$4
S1='TestDF21LocatorRuns.*|TestDF52LocatorRunKeepsFormat|TestDF62IndexParsers|TestDF63(GroupLocRecs|LocatorRunTruncatedUnderMapping)|TestDF21ConsolidateSmallPacks|TestDF169.*|FuzzDF21LocatorRun|TestFB03_(Loc.*|RetiredPackIsAbsent|PackFDCacheRetirement)'
S2='TestDF157(DamagedPackServesAndHeals|BesideTraffic|RetiredPackStaysGone|NoSourceThenCopies|LostFileWrite|AbsentAtOpen|ShutdownAndCrash|RecordForms)'
S3='TestDF49(UsageFollowsFlips|GraphMatchesFullScan|GraphConcurrentWrites)|TestDF22RemoteRetireThroughGC|TestDF167Group.*|TestDF75SealSyncFailureBlocksRetirement|TestDF79DefaultPassConvergesOnRetiredContent|TestDF144Handoff|TestDF141RemoteAndBackup'
S4='TestDF21LocatorCorpusDedup|TestDF151GroupLifecycle|TestDF143AppendDuringMaintenance|TestDF140OnlineMaintenance|TestDF159CheckBesideRetirement|TestDF145Maintenance|TestB4OldReadersSurviveRetirement|TestFB05RewriteBudgetRetiresDeadSeparately|TestDF14Ordinal.*|TestFB06(TagLevel.*|Generation.*)'
i=0; for s in "$S1" "$S2" "$S3" "$S4"; do i=$((i+1)); ( t0=$SECONDS; timeout -s QUIT 105 $B -test.v -test.run "^($s)\$" > /home/user/lab/$3.$i.log 2>&1; echo "$((SECONDS-t0)) s" >> /home/user/lab/$3.$i.log ) & done; wait
for i in 1 2 3 4; do echo "shard $i: pass $(grep -c '^--- PASS' /home/user/lab/$3.$i.log) skip $(grep -c '^--- SKIP' /home/user/lab/$3.$i.log) fail $(grep -c '^--- FAIL' /home/user/lab/$3.$i.log) $(tail -1 /home/user/lab/$3.$i.log)"; grep -E '^\s*--- FAIL|^panic|SIGQUIT' /home/user/lab/$3.$i.log; done
