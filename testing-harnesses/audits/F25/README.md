# F25: beyond pairwise redundancy and the storage frontier

Verdict: LIMITED. Three mechanisms confirmed on frozen holdouts as lab prototypes or settings; no native patch.

Question: after the engine's best practical optimization, how much redundancy is left, where, and what would take it?
Source: DF53 close 8d660e0d (latest closed batch at claim). Branch audit/df-f7-f14, directory F25 only.
Corpus: 7 dev npm families (jquery, lodash, esbuild binaries, caniuse JSON, moment tarballs, 100 small packages, random)
and 4 holdout families named by no earlier audit, rules committed (HOLDOUT.md) before each holdout fetch or run.

Central answer. Under deep optimization, text and data stores stay 1.7-2.3x above solid xz -9e on dev and
1.5-3.5x on holdout (binaries 1.1x with the strong policy; gzip tarballs need canonical streams, F25-I005).
The slack sits in three places, largest first:
1. Roots. Current versions are kept whole and coded alone; across objects they still share most of their bytes
   (holdout roots independent xz 177K vs solid 66K on vuecore). One shared component priming every root (F25-I003)
   cut holdout root bytes 21-34% vs the engine, exact; it loses 4% on a heterogeneous dev collection, and it needs
   rebuild-on-delete under DF47's live-cover contract before it could ship.
2. Per-record files. Each authority record costs a 4 KiB file, and the planner prices that, so it declines small
   deltas. The existing opt-in record groups (F25-I002) cut holdout physical bytes 10-37% on 3 of 4 families.
3. Delta coding. The copy-op program leaves short matches as literals; hybrid frames (F25-I001) that code non-copied
   bytes with LZRC primed on the frame's own copy sources cut holdout delta payload 13-17%, exact, at about the same
   base reads. Deltas are a small share of these stores, so the store-level gain is 0.2-0.6% on holdout (8.7% jquery).

Prior negatives revisited: DF16 (primed DEFLATE frames) failed on window size; LZRC's large window makes priming pay,
but its 273-byte match cap makes pure primed frames lose badly on copy-heavy data (caniuse +110%), hence the hybrid.
Files: IDEAS.md (F25-I001..I005), EVIDENCE.md (ledger, qualification, noise), HOLDOUT.md, STATE.md, code/, raw/,
patches/README.md. Lab harness code/zeros3_f25lab_test.go.txt (tag f25lab) runs inside a detached 8d660e0d tree.
Limits: one host, small corpora (up to 76 MB logical), sizes deterministic but timings single-host; read costs for
F25-I002 are the planner's model only; I001 and I003 were measured without record groups, so the three gains do not
simply add; no production patch, fuzz or durability tests; no service-level claim.
Refs at close: main 2ac9caba unchanged; research/next moved by DF54 (not by F25); only audit/df-f7-f14 written.
