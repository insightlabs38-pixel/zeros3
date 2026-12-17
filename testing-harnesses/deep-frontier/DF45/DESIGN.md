# DF45 design: producer identity and value admission for the plan cache

## Problem (Phase A, `raw/phaseA`)
Every DF24 plan-cache key bound the executable's SHA-256, so any rebuild (another directory, a doc-only commit,
an unrelated fix) made the whole cache unreachable. F20 measured that 13 of 15 real upgrades changed no cached
output, and that delta options (`P`) hold about 95% of the cache's CPU value. A sound identity has to follow
the code that produces an entry, not the binary.

## Kinds and their producers (from source, `TestDF45ProducerIdentity` log)
| kind | entry | producer roots (callers of get/put/key/touch) | closure (decls of 7,9xx) | identity |
|---|---|---|---|---|
| P, O | delta options per (target, base list); option ids | pairOpts, pairBegin, memOptsPar, pairCached | ~520 | producer |
| D, E | verified shortlists; program estimates | regionCands, shortlistKey, estimates, save | ~143 | producer |
| R | read-cost table per model and block | readTab, saveReadTab | ~59 | producer |
| S | settled-partition markers (reads R) | solve, partSig | ~145 (+R) | producer |
| C | CDC option ids (key only) | cdcOpt | ~117 | producer |
| F, K, L, N | features; kept-record ids and layouts; canonical recipes | generate, keepOpt, canon* | ~3,400-3,900, 15 unreviewed escapes | executable |

## Mechanism
1. **Generated producer digest per kind.** The guard test type-checks `zeros3.go` (go/types) and computes the
   static closure of each kind's roots: exact static calls; interface calls by rapid type analysis over the
   types the closure converts to an interface; a call through a function-typed field or variable pulls in
   every function that stores into it; a root's function-typed parameter pulls in the root's callers; struct
   types are hashed by the fields the closure uses (all fields once it converts, compares, keys a map with or
   positionally builds the type); package variables pull in their mutators and the `init` functions that set
   them. Declarations are hashed by their token streams (no comments, no layout). A kind that reads another
   kind's entries (its closure holds that kind's root) binds that kind's digest too.
2. **Declared boundaries** (`df45Cut`, each with a contract): content reads (`authMigrator.load/source`,
   `rgGraph.source`, `Store.manifestBytes`, `authCtx.*`, `authBody.ReadAt`) return the bytes the key's SHA-256
   names; `Store.*` store state (stored or not, where) is re-read by every use; `rgGraph.spend` decides only
   whether work runs (an unfinished result is not cached). Interfaces whose values enter a closure from outside
   (fields, package variables, root parameters) are listed; a kind is trusted only if every such escape is
   reviewed (`df45Reviewed`: context cancellation, the `rgGraph.source` reader). Otherwise it keeps the
   executable identity (F, K, L, N today).
3. **Runtime key.** `params[kind] = H(format version, "producer "+rgProducerSums[kind] | "exe "+SHA-256(exe),
   rgBuildIdent, non-zero policy JSON, non-default internal switches)`. `rgBuildIdent` binds the toolchain,
   GOOS/GOARCH and every build setting except VCS fields, `-trimpath` and `-buildmode`; a binary that reports
   `vcs.modified=true` keeps the executable identity for every kind. Zero-valued policy fields and default
   internal switches no longer enter keys (F20-I022); a producer that reads a new field is in its closure.
4. **Guard.** `TestDF45ProducerIdentity` fails when the table differs from the source
   (`ZEROS3_PRODUCER_UPDATE=1` rewrites it), so a producer change cannot keep an old key, and also checks
   that the compiled table equals the source's. `TestDF45ProducerMutations` checks the analysis itself on
   source variants (doc-only, unrelated code, an unused struct field, an encoder edit, a read-table edit, key
   construction, a function stored into a producer's hook, an unreviewed interface escape).
5. **Value admission (Phase C).** Entry files are named `<kind letter><key hex>`. When the budget is full, a new
   entry displaces entries of a lower rank (S > P > R > L > F > D, E, N > unknown) that existed before the pass
   and that the pass has not used, least recently used first, only if they free enough; otherwise it is refused
   as before. A pass never displaces its own rank, its working set, or an entry a concurrent pass touched.
   `ZEROS3_PLAN_CACHE_EVICT=refuse` is the DF28 control. Complete-pass eviction and the DF28 space gate are
   unchanged.

## What is unchanged
Entry frames (ZPC1, CRC-32C, embedded key), payload codecs, the proof boundary (a cached option publishes only
after apply re-encodes it from verified reads and proves it), complete-pass eviction, the space gate, and every
store format. Old entries (64-hex names) are unreachable under the new keys and are removed by the next
complete pass, or displaced first under pressure. A DF44 binary on a DF45 cache sees only misses.

## Known gaps
- Soundness rests on the declared boundaries and the reviewed escapes; a binary built from a modified clean
  tree that skipped the guard test (e.g. `-buildvcs=false` on uncommitted edits) would trust a stale table.
- F, K, L, N stay on the executable identity: their roots are the whole generate/keep orchestration.
- Prices live inside P entries, so a pricer change (DF44's coder) invalidates P (I1 in IDEAS).
- A rollback across a real producer change is cold: the complete pass after the change evicts the old
  generation (F20-I004 not adopted).
