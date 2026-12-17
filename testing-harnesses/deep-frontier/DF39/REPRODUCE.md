# Reproduce DF39

From the repository root at the DF39 close commit (Go 1.27.0, standard library only):

```bash
scripts/validate.sh fast
```

```bash
Q_OUT=testing-harnesses/deep-frontier/DF39/raw/qual T1_TIMEOUT=40m Q_UPDATE_COSTS=1 scripts/validate.sh root-qualify
```

```bash
Q_OUT=testing-harnesses/deep-frontier/DF39/raw/authority scripts/validate.sh authority
```

```bash
python3 testing-harnesses/z4/c1/g1_ledger.py /tmp/g1.json --evidence testing-harnesses/deep-frontier/DF39/raw/authority/authority.json testing-harnesses/deep-frontier/DF39/raw/authority/authority-native.json
```

Targeted checks:

```bash
go test -count=1 -run 'TestDF39' -v .
```

```bash
ZEROS3_G1_RETIRE_ALL=1 go test -count=1 -run 'TestDF39|TestB4DeadDigestReusedDuringPass|TestFB10MultipartCopyProvenance|TestDF22RemoteMultipartAndCredentials|TestDF35SmallContextStoreLifecycle' .
```

```bash
go test -race -count=1 -run 'TestDF39|TestP1B_CrashMatrix|TestB4|TestFB08|TestDF22|TestDF38' .
```

Phase C (idle machine only; the incumbent is `2fad4a4d`):

```bash
testing-harnesses/deep-frontier/DF39/code/holdout.sh /tmp/df39-holdout "101,1 102,1 103,1 104,2" 3
```

```bash
python3 testing-harnesses/deep-frontier/DF39/code/holdout_rules.py /tmp/df39-holdout
```

One profiled run:

```bash
ZEROS3_DF39_PROFILE=1,1 go test -count=1 -run '^TestDF39IntegratedProfile$' -v -cpuprofile /tmp/cpu.prof .
```

Mutants (each is applied by hand to a scratch copy; the tree must be restored afterwards):
- M-B4: replace the `maintDropBrokenRevived` call with a faked `rep.BrokenRevived++`; `TestDF39OrphanBodyReusedDuringPass/maint-swapped` fails.
- M-IDX: insert each batch in reverse in `insertMixed`; `TestDF39BatchedIndexEqualsSerial` fails.
- G1: set `g1NoReach`; `TestDF39_G1HookOracleSequence` fails.
- M2 (FB08): ignore the time term in `nativeWireWorth`; `TestDF39_NativeWireChooserBudget` fails.
- t1run: drop the quoted-child check in `parse`; `TestQuotedChildResultIsNotAResult` fails.
