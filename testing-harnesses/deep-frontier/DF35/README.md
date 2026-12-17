# DF35 · Metadata compression and small-object storage

**Verdict: DF35_PARTIAL.** One native mechanism is adopted and confirmed on a frozen holdout: it cuts
small-object stores by 6.5-14% with no new format. The two largest remaining metadata costs (raw JSON journal
history, per-record pack framing) need format or journal-contract changes and are handed off with measurements.

## Where the bytes go (DF34 engine, after the maintenance chain; LEDGER.md, raw/dev-df34-engine.jsonl)
For a package tree (npmA, 2,489 files) the store holds 2,287 B per object: payload 1,432, **manifest 295**,
pack record framing 181 (44 B header + 52 B index entry, twice per object), **journal 374** (one JSON frame per PUT, kept
forever). Synthetic 1 KiB objects: 1,511 B with 846 B of metadata. F16's map reproduces to within a few bytes.
Manifests and small files are short records that DEFLATE codes on their own, from an empty window, so it
only halves them.

## Engine change (`zeros3.go` sha256 fa8c935a..., commit ec0ecf2a)
**Small-record pack context** (`chooseSmallRecordContext`, in `stagePackWithin`): when maintenance stages a
hot or warm pack (gc, repack, compact, tier moves, optimize) whose batch has >= 64 records of <= 4 KiB, it selects
a 16 KiB context by COVER (the existing `coverPackDict`) from half the small records (split by digest). It prices
the context on the other half and keeps it only when the scaled saving repays both stored copies with 25% to
spare. The pack then uses the existing pack-local preset layout (codecs 4/5, feature `packlocaldict`, C13):
two verified copies of the context, members coded against it. The context is not a CAS chunk and reaches
no namespace, manifest, bundle or replication identity. A member-less context (all of its records skipped)
re-stages the pack without it. Cold packs keep LZRC and DF33 dictionaries. No new on-disk format, no journal or
authority change. The engine already carried this layout for an explicit `-preset-dictionary` (research flag).
DF35 makes it automatic and self-pricing.

## Results (frozen holdout, FROZEN.md; DF34 close vs DF35, same harness and inputs; raw/holdout-cmp.tsv)
| family (objects) | DF34 B | DF35 B | change | manifest B/obj | GET p50 us | maint wall s |
|---|---:|---:|---:|---:|---:|---:|
| D-npm, new (1,468) | 2,560,000 | 2,199,552 | **-14.1%** | 293 -> 132 | 12.4 -> 15.0 | 0.25 -> 0.68 |
| H-json2 (1,422) | 5,320,704 | 4,976,640 | **-6.5%** | 294 -> 133 | 35.5 -> 29.4 | 0.34 -> 0.51 |
| H-npm (15,360) | 27,529,216 | 24,170,496 | **-12.2%** | 293 -> 135 | 13.9 -> 7.4 | 1.69 -> 3.54 |
| small-object aggregate | 35,409,920 | 31,346,688 | **-11.5%** | | | |
| H-ver, rnd (large controls) | identical | identical | 0.0% | | noise | |
Rules R1-R3 and R5 pass. R4 (GET/HEAD p50 <= 1.25x) passes on every small-object family but fails as written on
the two large controls: their stores are byte-identical and their p50 is 1-4 samples. Post-holdout repeats
(labeled, raw/posthold-*) show 2x run-to-run swings on both engines. Dev panel at 16 KiB: npmA -10.6%, synthetic 20K -26.0% (its
vocabulary favours a context); jsonA -2.1% (screened at 32 KiB only). Every lane passed `Verify(true)` and read every
object by SHA-256. Maintenance writes fall 6-15%, but its CPU rises 1.6-3.1x (wall 1.5-2.7x) on small-object stores, because DEFLATE
re-primes its window for every record. 16 KiB cost 60% of 32 KiB's CPU for the same bytes; 8 KiB loses 2%
on synth. Open, LIST and PUT paths are unchanged.

## Not done (IDEAS.md I1-I5)
The journal (374 B/object on npmA, half of a churned store per F16) is now the largest metadata cost. Compact
records exist only on opt-in J2, whose group framing eats most of their gain, and sealed compressed history needs a new
multi-file journal contract (owner-level retention side untouched). Pack header/index digest dedup (~3%) needs
a new pack format. Binary manifests (FB-09) store larger (220 B) than JSON manifests under the context (133 B).
The context is not applied to cold LZRC packs (I3).

## Qualification (raw/qualification.txt)
Strict root suite PASS on frozen 76524ba1: 2,168 tests, 1,924 pass, 244 policy skips, 5 added (4 DF35 tests + a fuzz
seed run), none removed, no PASS->SKIP. One exact acknowledgement: Q1 L-20 `TestFB08NativeWireSelection` (failed
once under load, passed on rerun). It also fixes the DF33-handed-off `TestFB08NativeStreamKeepsVerifiedPrefix` race
(0/400 loaded failures). Targeted race, fuzz `FuzzDF35SmallContext` (8,717 execs), 4/4 mutants killed,
reproducible standard-library build. The DF34 binary deep-verifies a DF35-maintained store. Authority gate not
run: no authority selection or publication change. Limits: one 4-vCPU host, hot tier, no real cloud, no power loss.
