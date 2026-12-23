#!/bin/sh
# focused.sh BINARY [RACE_BINARY]: the named tests of raw/tests.txt, one process each, in both storage modes.
new="TestDF156RestoreFromDomainsAlone TestDF156GenerationBesideWriters TestDF156CutOrder TestDF156RetentionPinsSets TestDF156IncrementalAndBounded
 TestDF156CrashCuts TestDF156DomainReplaced TestDF156DamageAndRefusals TestDF156LooseAndBodies TestDF156OwnershipAndOldConfiguration TestDF156Table TestDF156Root FuzzDF156Table"
# neighbours: pack sets (same encoder, sync, retirement, repair), handoff of a protected store, volumes and appends under protection
old="TestDF141Code TestDF141Geometry TestDF141LocalRepair TestDF141DomainsRebuild TestDF141DomainRepairAndReplacement TestDF141LocalToDomains
 TestDF141Refusals TestDF141Lifecycle TestDF141KeepsWhatIsNotCovered TestDF141LongColumns TestDF141CurrentPacks TestDF141RemoteAndBackup
 TestDF141BesideAServer TestDF141FullDisk FuzzDF141SetFile TestDF142MoveExact TestDF143HandoffCarriesLocalProtection
 TestDF143HandoffRefusesDomainProtection TestDF143AppendUnderProtection TestDF143ProtectionRebuildsVolumes"
one() { a=$(date +%s%N); ZEROS3_G1_RETIRE_ALL=$2 timeout 110 $1 -test.run "^$3\$" >$4 2>&1; r=$?; echo "$5 $3 rc=$r $((($(date +%s%N)-a)/1000000)) ms $(grep -c -- '--- SKIP' $4) skips"; [ $r = 0 ] || tail -5 $4 | cut -c1-400; rm -f $4; }
if [ "$1" = one ]; then shift; one "$1" "$2" "$3" "$(mktemp)" "$4"; exit; fi
for t in $new $old; do echo "$1 0 $t normal"; [ "$t" = "${t#Fuzz}" ] && echo "$1 1 $t retire-all"; done | xargs -P3 -L1 "$0" one
[ -z "$2" ] || for t in TestDF156GenerationBesideWriters TestDF156CutOrder TestDF156RetentionPinsSets TestDF141BesideAServer; do echo "$2 0 $t race"; done | xargs -P2 -L1 "$0" one
