# DF135-I1: static coding for actually admitted DF132 reference pages and programs

**Held as a distinct format study**, not rejected as a general compression direction. Native DF135 pin `6a8f18084021014b79f5b379c56c77554baa746e` engine `09f279f0e8ef237400e423185b922abaf96ff9e2`. No native format or engine change, no cumulative work.

Use actual owner `choosePackReference` with the hot/warm static incumbent enabled; only assess the reference pages it admitted and the relative records that `packCompressor.encode` actually chose. Decode each incumbent page and compare to its exact original, inflate every chosen relative program, then encode those exact page/program byte sequences with the native DF135 static block coder and require byte-identical decode. Count a minimum one-byte discrimination cost per static candidate. Per-record selection retains incumbent on no gain. This is byte-level codec economics, not a new readable reference format: the existing codecs 8/9 still require the existing representation. A new discriminator or codec and capability fence must precede any native adoption.

11 original panels (eight actual public Loghub files in 8 KiB rows, three groups of current owner Go test files in 16 KiB rows) all refused reference before static coding. The second pass uses the existing independently sourced five real wheel collections from audit unit051; native CDC boundaries, exact deduplication, stable source order, native reference admission. Four cohorts produce actual paid references. Results include only page payloads and actual selected relative-record payloads, not full pack file overhead or other record coders.

| Actual collection | Page bytes stock→min | Chosen relative bytes stock→min | Additional static encode CPU-proxy wall, page + program |
|---|---:|---:|---:|
| Dev wheels | 21,866→21,550 | 1,113,327→1,082,503 | 2.57 + 54.26 ms |
| Held wheels | 120,988→120,164 | 2,035,338→2,006,698 | 5.48 + 117.30 ms |
| Confirmation wheels | 146,847→144,805 | 512,743→506,562 | 8.85 + 36.28 ms |
| Multidict wheels | 246,849→246,376 | 904,209→886,781 | 13.04 + 56.49 ms |
| xxhash wheels | No admitted reference | Not applicable | Not applicable |

Per-page savings ≤1.5% of incumbent page bytes on these compressed-member collections rather than the originally projected 8% from ordinary records. Actual relative programs save ~1.2–2.8%; all but one chosen program on the four admitted cohorts win the size-only comparison. Entire packs contain other records and framing, so total pack savings are below the affected payload percentages. Extra encode times are elapsed and only separately measured static trials, not service CPU or complete staged-pack overhead. Decode speed was not timed, and there is no native format compatibility or whole lifecycle claim.

**Next discriminating step:** use existing paid CRD/schema/locale collections (rather than more arbitrary opaque wheels), measure actual combined bytes including new codec/fence and indexing overhead, paired encode and exact read/decode cost, then qualified lifecycle. Shared table sets (DF135-I2) may matter for smaller programs independently, and a better page reference grammar is separate. Do not turn this modest compressed-member result into a global default.

The complete test is in code, with public source manifests/raw hashes in raw. Run the test against the exact engine using local corpus directories (Loghub as in unit062, wheel manifest layout as in unit051): `ZEROS3_REF64_DATA=/logs ZEROS3_REF64_SOURCE=/owner-root ZEROS3_REF64_WHEELS=/wheels go test -v -run '^TestBacklogRef64$' zeros3.go zeros3_backlog_ref64_test.go`. Raw initial and expanded runs pass.
