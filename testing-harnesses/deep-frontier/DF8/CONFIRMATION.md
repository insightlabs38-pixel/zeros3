# DF8 frozen comparison

Run GNU M4 and GNU patch with independently verified original downloads.
Keep the first pair and complete history as separate cohorts. Reverse
the family, cohort and native lane order in the second run. Token
observations for these families have not been used for tuning.

The signed lanes are CDC, allocation-priced and access-priced archive,
GF2, DF1 dense GF7, relative adjacent, relative oldest, DF3 mixed,
fixed-code detached flat phrases, and oldest overlapping source
decision pages shared by the source root and its dependents. The
last lane keeps the existing verified translator and chooses the
synthetic codebook from the detached page collection. It uses the
incumbent greedy match discovery and 1,024-decision source cells.
Whole page intervals remain charged. The flat compatibility control
uses the preregistered content-dependent 128 boundary parameter.

Compare independently packed flat and hierarchical decision catalogs
with raw target bitspan fallbacks. These prototype readers perform
exact whole and sparse pack reads. Their storage evidence does not
constitute a signed service benchmark. The native 384 KiB GF3 locality
bank remains the byte-phrase control. The existing DF2 curl composition
receipt supplies the matched long-history predecessor-replay control.

In native lanes use the same target signed requests and ordinary
reader. Neither verified replay reuse nor request coalescing is
enabled. Perform isolated pre-evicted 4 KiB, 64 KiB and whole queries,
then two 22-operation rounds, reversing the second. Record actual
page eviction. Verify both original wire and closure in visible,
snapshot-pinned and post-retirement states. Cost staging, native
proof, physical placement, and currently retained allocation
separately. Exact sample tails are descriptive.

```sh
df8=testing-harnesses/deep-frontier/DF8
python3 "$df8/fetch.py" confirmation /tmp/df8-confirm-a
python3 "$df8/fetch.py" confirmation /tmp/df8-confirm-b
GOMAXPROCS=2 go test -c -o /tmp/df8.test .
GOMAXPROCS=2 ZEROS3_DF8_ISOLATE_COLD=1 ZEROS3_DF8_CONFIRMATION=/tmp/df8-confirm-a \
  /tmp/df8.test -test.v -test.run '^TestDF8(FrozenConfirmation|PriorBytePhrasesConfirmation)$' -test.timeout=19m
GOMAXPROCS=2 ZEROS3_DF8_ISOLATE_COLD=1 ZEROS3_DF8_CONFIRMATION=/tmp/df8-confirm-b ZEROS3_DF8_REVERSE=1 \
  /tmp/df8.test -test.v -test.run '^TestDF8(FrozenConfirmation|PriorBytePhrasesConfirmation)$' -test.timeout=19m
```

## Eligibility amendment

The first frozen run retained the M4 1.4.19 refusal at the existing
4,096-block translator limit. Keep both native constraints and
candidate choices fixed. The new driver preserves each capped input's
wire pin, evaluates its non-token native arms as usual, and offers
detached candidates only to eligible cohorts. Finish the M4 pair using
the original digest-checked bytes. Run the preregistered gawk reserve
with the same detached compiler and strongest native controls to
replace the missing long-history token comparison.

In the initial directory, M4 was read for digest and two eligible
token parses before the refusal. Continue the unaffected GNU patch
arm from that original binary and repeat it in reverse. The driver
change alters routing and the reporting of limits. It leaves compiled
programs, candidate selection, and request schedules as frozen.

```sh
python3 "$df8/fetch.py" reserve /tmp/df8-reserve-a
python3 "$df8/fetch.py" reserve /tmp/df8-reserve-b
GOMAXPROCS=2 ZEROS3_DF8_ISOLATE_COLD=1 ZEROS3_DF8_RESERVE=/tmp/df8-reserve-a \
  /tmp/df8.test -test.v -test.run '^TestDF8ReserveConfirmation$/^gawk$/^n4$/^(cdc|archive|relative-oldest|detached-overlap-shared)$' -test.timeout=12m
GOMAXPROCS=2 ZEROS3_DF8_ISOLATE_COLD=1 ZEROS3_DF8_RESERVE=/tmp/df8-reserve-b ZEROS3_DF8_REVERSE=1 \
  /tmp/df8.test -test.v -test.run '^TestDF8ReserveConfirmation$/^gawk$/^n4$/^(cdc|archive|relative-oldest|detached-overlap-shared)$' -test.timeout=12m
```

M4 1.4.20 also reaches the parser cap. The first eligible-pair run
exposed a separate native recipe validator refusal on M4 1.4.18
for the overlapping tape. Keep the candidate rule fixed and record
the refusal as a normal CDC fallback for the affected target.
Retain the original run. Repeat unaffected choices independently.
The complete M4 physical baseline uses the initial amended run,
with the eligible pair repeated in reverse. Use gawk for the
second long-history token comparison. Treat separately sampled
heap peaks as instrumented requests rather than timing controls.
