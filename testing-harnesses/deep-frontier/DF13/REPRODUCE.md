# Reproduce DF13

Use Linux, the pinned Go version, two Go processors, and a filesystem
with physical block allocation accounting. Earlier Lua development
uses the extracted DF12 Lua tar releases. The standalone engine build
remains one file.

```sh
df=testing-harnesses/deep-frontier/DF13
work=/tmp/zeros3-df13
mkdir -p "$work"
python3 "$df/fetch.py" "$work/a"
python3 "$df/fetch.py" "$work/b" --reverse
python3 "$df/fetch.py" "$work/cohort-a" --cohort
python3 "$df/fetch.py" "$work/cohort-b" --cohort --reverse
export GOMAXPROCS=2
go test -c -o "$work/df13.test" .
ZEROS3_DF13_CONFIRM="$work/a" "$work/df13.test" -test.v -test.run '^TestDF13Confirmation$' -test.timeout=24m > "$work/a.log"
ZEROS3_DF13_CONFIRM="$work/b" ZEROS3_DF13_REVERSE=1 "$work/df13.test" -test.v -test.run '^TestDF13Confirmation$' -test.timeout=24m > "$work/b.log"
ZEROS3_DF13_COHORT="$work/cohort-a" "$work/df13.test" -test.v -test.run '^TestDF13Cohort$' -test.timeout=10m > "$work/cohort-a.log"
ZEROS3_DF13_COHORT="$work/cohort-b" ZEROS3_DF13_REVERSE=1 "$work/df13.test" -test.v -test.run '^TestDF13Cohort$' -test.timeout=10m > "$work/cohort-b.log"
python3 "$df/summarize.py" "$work/a.log" "$work/b.log" "$work/cohort-a.log" "$work/cohort-b.log"
```

The initial audit and documented diagnosis are separate from the
frozen confirmation. Set `ZEROS3_DF13_LUA` to the extracted Lua
tar directory to include the authentic development panel.

```sh
go test -v -count=1 -run '^TestDF13(Audit|Development|Scale|NativeSkew)$' -timeout 12m .
ZEROS3_DF13_CONFIRM="$work/a" go test -v -count=1 -run '^TestDF13(DiagnosedQuery|RetentionRecovery)$' -timeout 8m .
go test -race -v -count=1 -run '^(TestDF13(ThresholdOracle|ContextualSignature|ResidualCoverage)|TestAuthoritySimilarity(IndexedCandidatesScopeAndFallback|OneTargetUsesPriorGeneration|SnapshotPinsAndReactivation|RunCorruption|Refresh)|TestAuthorityNativeClosureTransferAndInterruption)$' -timeout 6m .
go test -run '^$' -fuzz '^FuzzDF13Threshold$' -fuzztime=3s -parallel=2 .
go build -o "$work/zeros3" zeros3.go
```

Raw events distinguish stage allocation and writes, signed read latency,
native verifier counts, decoded-source loads, modeled marginal and
grouped exact records. The invariant checks verify proof on publication,
then reopen and verify the snapshot and post-retirement closure.
