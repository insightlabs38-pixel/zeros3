# DF24 method

## Question and incumbent

Can a small change to a store cost optimizer work proportional to the analysis it
affects rather than to all retained data, without changing any plan? The incumbent
is the research/next engine at DF23's close (`506c825`, test binary `base.test`).
Its only reuse was C6/C7's whole-store no-change memo (`-reuse-analysis`), which is
opt-in and misses on any change, plus DF17's in-pass read memo.

## Where the time went (baseline profile, DF20 dev, eager)

`TestDF20Lifecycle` with `ZEROS3_DF20_POLICY=eager` (whole-store `AuthorityOptimize`
and incremental placement after each of 16 epochs, 24 releases of TypeScript, grep
tar and mime-db, 171 MiB) spent 342.7 of 345 CPU-s in optimization
([profile](raw/baseline-profile.txt)). Candidate generation was 80%: encoding
options (memOpts) 48% and shortlist verification 28%, dominated by base index
builds (28%) and matching (30%), with DEFLATE pricing of envelope pieces ~9%.
The search and its read-cost model were ~10%. Epochs 12-15, which changed nothing, still cost ~34 s each,
because every pass rebuilt every candidate.

## Design (zeros3.go, section 16e1, "incremental planning")

Immutable analysis is cached in `plan-cache/` under keys built from content
identities and generation parameters only:

| kind | key inputs | value |
| --- | --- | --- |
| F features | content SHA-256 + size | sketch, region fingerprints, sparse pages, chunk prices |
| D shortlist | target + ranked candidates with every field the verifier reads | verified singles and sets |
| E estimates | target | program estimate per base list (table, ≤256 entries) |
| P options | encoder, target, one base list | delta options by component SHA-256 + read layout |
| L layout | a kept record's marshalled bytes | units, COPY spans, header pieces |
| S settled | a partition's full search input (below) | "the search left it unchanged" |
| R read costs | model + block (one table) | modeled sparse/whole read cost per closure identity |

Every key also binds a format version, the executable's SHA-256 and the
generation-relevant policy (weights, scope and apply flags are excluded), so a
stale entry cannot be addressed. Dynamic state is never cached: stored/unstored
components, physical prices, write costs, record metadata, reachability,
retention, scores and the selection are recomputed every pass. Entries are
CRC-32C framed with their own key; damaged entries are misses and are removed.
No fsync. Budget 256 MiB: a pass writes new entries while within budget and
then evicts least-recently-used entries it did not use; it never evicts its own
working set, so a working set larger than the budget is partly reused instead of
rewritten every pass (`ZEROS3_PLAN_CACHE=<MiB>|off` is the experimental control).

Options are cached per base list rather than per target, so a target whose
shortlist gains one base encodes only that base. Results that skipped a read
failure (or deferred work) are not cached.

**Settled partitions.** With joint placement off the objective is separable over
interaction partitions. A partition's signature hashes the search policy, model,
block size and, per node in content order, its flags, current option and every
option's immutable identity with its dynamic prices (component physical bytes,
compression, external references, writes, record bytes). If a search left an
identical partition unchanged, the next pass skips it. This is exact for the
deterministic solver except that a partition's float objective is evaluated
alongside other partitions' sums; MinGain's 1% hysteresis absorbs that rounding
context. Joint placement, oracle runs and structural/canonical options are never
memoized.

**Read costs.** A closure's modeled read cost is a function of the selected
options' identities, their components' raw/compressed flags, depth and the
model; values are stored bit for bit, so a hit returns exactly what pricing
would.

**Safety.** A cached option publishes only through the ordinary path: apply
re-encodes it from verified CAS reads, requires the planned SHA-256 and proves
the record. Deep verify, repair, GC and pruning never read the cache.

**Work interface for DF27.** `OptimizePolicy.WorkBudget` (`-work-budget-mib`)
bounds the content bytes a pass analyses afresh; the rest is deferred and the pass
plans with what it has (`Deferred` in the report). Because finished work is
cached, repeated bounded passes converge on the unbounded plan.

## Measurements

* Lifecycle lanes are DF20's `TestDF20Lifecycle` (unchanged harness), base binary
  vs candidate binary, one lane at a time on an otherwise idle 4-vCPU VM.
  Identity of plans is checked per epoch (changes and pack bytes).
* `alloc` in DF20 rows includes `plan-cache/`; `packs` does not.
* The scale control (`TestDF24Scale`) uses generated text families; it measures
  scaling only and is not authentic data.
* Correctness tests: `zeros3_df24_test.go` (differential graph signatures with and
  without the cache, twin-store lifecycle, damage, rot, restart, eviction, work
  budget, fuzzed decoders).
