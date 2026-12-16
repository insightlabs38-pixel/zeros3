# F43: hybrid generative residuals and procedural histories

Question: do compact deterministic sources pay off beyond objects that are exactly a generator's output, once they
are combined with ordinary chunks, sparse residuals, exact metadata and version histories? Generation identity is
producer-supplied (a ZG42 recipe from F42); nothing infers seeds, secret state or cryptographic output.

Pin: research/next aad58753e + F42 `f42-gensrc.patch` (kind-19 gensrc REP, feature `gensrc-v1`). F43 lab code:
`patches/f43-genresid.patch` (476 added lines over the F42 patch, final post-freeze version), harness
`code/zeros3_f43lab_test.go.txt` (tags `f42lab,f43lab`). Spec frozen in `FROZEN.md` (commit 32383dc6f) before
the held-out corpus (seed 4302) existed. Raw evidence: `raw/held/` (scored), `raw/dev/` (exploration).

## Verdict

Composition works and needs **no new representation**. A producer-declared recipe becomes a detached gensrc base
(kind-19 REP record, live while any dependent exists), and an object that is "that stream plus edits" is stored as
an ordinary XD delta envelope (COPY from the virtual base, ADD for the residual) proved byte-exact before
publication. On held-out data a 10.5-12.6 MB generated object with up to ~2.4% of its bytes changed costs 86-460 KB
instead of 10.5-12.7 MB; a four-version history over one generated base costs 160 KB instead of 43.1 MB (ordinary
CDC) or 13.5 MB (ordinary delta optimisation). The economic boundary is the residual: once the changed bytes are
large (>=~2.4% scattered, or 50% covered) the store saves only what the unchanged fraction is worth, and dense
numeric reinterpretation is refused by admission. Recommendation at the end.

## Architecture (as prototyped)

1. Producer supplies recipes (F42 ZG42: PCG64, Philox, SplitMix64, MT19937, ramps, records, const) and optionally
   declared extents `(targetPos, n, base, baseOff)`.
2. `labGenResid` (object already stored) or `labGenCreate` (direct creation, Part C) generates each base, finds
   copies with the engine matcher (dwDcore) or takes the declared extents, encodes the existing ZS3D envelope
   (`xdPublish`, tier hot = no LZRC frames, default = cold framing), and applies **admission**: publish only when
   envelope + new base record bytes <= 0.90 x the object's ordinary compressed price and at least one base copy
   exists. Otherwise `errGenResidNoGain` and nothing changes.
3. Envelope bodies go to CAS, `authProveContext` re-reads and proves the whole reconstruction against the object
   digest, bases are published first (synthetic manifest key = stream SHA, so versions and keys share one base),
   then the Delta authority record. Old builds refuse the store via `gensrc-v1`.
4. Reads: counter-based generators regenerate only the requested window (page-local); MT19937 must regenerate
   from the start of the stream (forward-only).

## Part A/B: held-out storage (allocation above the 45 056 B empty-store floor, after 4 maintenance passes and
compaction; K = 1000 B; from `raw/held/held-summary.txt`)

| workload | bytes | cdc | opt | gen | gen-hot | gen-decl | gen+opt |
|---|---|---|---|---|---|---|---|
| philox-sparse30 | 12.6M | 12653K | 12829K | 90K | 90K | 90K | 270K |
| philox-sparse3000 | 12.6M | 12653K | 12829K | 135K | 152K | 135K | 324K |
| philox-sparse300000 | 12.6M | 12653K | 12829K | 1937K | 1991K | 1286K | 2372K |
| philox-sparse2000000 | 12.6M | 12653K | 12829K | 5702K | 5702K | 5738K | 5968K |
| splitmix-cluster16 | 10.5M | 10551K | 10699K | 459K | 459K | 459K | 610K |
| splitmix-indel200 | 10.5M | 10551K | 10699K | 152K | 152K | 152K | 303K |
| splitmix-authentic-mid (300 KB real text inside) | 10.5M | 10551K | 10699K | 209K | 217K | 209K | 360K |
| splitmix-cover50 | 10.5M | 10551K | 10699K | 5612K | 5612K | 5612K | 5767K |
| hist-philox (4 versions) | 50.3M | 43098K | 13480K | 160K | 160K | 160K | 926K |
| hist-urandom-h (control, same edits) | 50.3M | 43274K | 13488K | - | - | - | - |
| xkey-splitmix x3 keys | 10.5M each | 10551K | 10699K | 135K | 135-152K | 135K | 295K |
| framp32-vals3000 | 6.3M | 4182K | 4358K | 131K | 135K | 135K | 319K |
| framp32-allulp (all values shifted 1 ulp) | 6.3M | 4141K | 4317K | 4141K (refused) | same | same | 4317K |
| mt-sparse300 (MT19937) | 6.3M | 6349K | 6525K | 86K | 86K | 86K | 266K |
| git-zeros3go (authentic, 4 revs) | 21.0M | 2257K | 2380K | - | - | - | - |
| gzip-text (authentic) | 1.5M | 1597K | 1769K | - | - | - | - |
| pcm-audio (authentic, 2 versions) | 4.0M | 1573K | 2019K | - | - | - | - |

`opt-arch` matches `opt` within 16 KB everywhere. The opt/gen+opt surplus (~150-180 KB per object) is the
optimizer's retained plan cache, not data.

Attribution (H2): the generated and `os.urandom` histories with the identical edit program give opt 13480K vs
13488K (0.06%): ordinary delta reuse across versions is not caused by generation. The generative arm then removes
the remaining base stream (13.3 MB -> 160 KB), i.e. the extra saving is the base itself.

Crossover (sparse Philox, 12.6 MB): 30 / 3k / 300k / 2M changed bytes -> gen 0.7% / 1.1% / 15.3% (gen-decl 10.2%)
/ 45% of cdc. The residual is the cost: XD envelope 24 KB at 3k edits, 775-814 KB at 300k, 4.0 MB at 2M. Scattered
edits cost ~2.6 B of envelope per changed byte at high density (op headers); clustered edits cost ~1 B per byte.

## Hypotheses (frozen; scored on held-out)

| | result | detail |
|---|---|---|
| H1 storage <=10% of cdc where <=25% changed | **fail** (2 of 11) | philox-sparse300000 15.3% (gen-decl 10.2%), philox-sparse2000000 45%. All others 0.7-4.4%. 2M edits is 15.9% of bytes, so it is in scope and fails; the residual, not the base, dominates past ~1% scattered density. |
| H2 attribution | pass | opt 0.06% apart; gen saving 13.3 MB >= 90% of base. |
| H3 admission safety | pass for gen/gen-hot/gen-decl; **fail as written** for gen+opt | framp32-allulp refused, stays 4141K = cdc. gen+opt exceeds cdc+64 KiB on several workloads only by the optimizer's ~176 KB plan cache (opt itself is +176 KB over cdc everywhere). Not a residual effect, but the frozen rule counts it. |
| H4 correctness | pass | every version byte-exact whole/range across reopen in every arm; verify -deep OK on every store; 8/8 invalid descriptors refused with the floor restored (45056); a corrupted envelope fails closed (3 read errors, verify reports 6 issues, no wrong bytes). |
| H5 residual form within 2x of best sparse patch | **fail** (1 of 4 >= 4 KiB) | philox-sparse3000: XD 24 047 B vs patch+xz 9 756 B (2.46x). Others 1.10x (2M), 1.17x (300k), 1.87x (framp). XD pays ~1 KB fixed plus per-op headers that a delta-coded offset list avoids. |
| H6 reads (counter-based) | **fail** on one workload | median 4 KiB first touch vs cdc: 2.0-2.7x (sparse3000, hist, cluster16), but 8.4x gen / 4.9x gen-hot at 300k edits. 8-way concurrent whole read 570-1862 MB/s (>=300 passes). MT19937 (not scored): 43-48x first touch, 74-77 MB/s. |
| H7 direct creation | final equal: pass; peak <=2%: **fail** (2 of 6) | final allocation identical to upload+adopt in all 6. Peak above floor = the residual itself: 0.68% (sparse3000), 9.8% (300k), 3.9% (cluster16), 1.37% (framp), 1.52% (authentic-mid), 0.98% (indel). Upload peaks at 101-110% of the object. The 2% bound is wrong for dense or clustered residuals; there is no transient beyond the residual. |

Post-freeze changes (labelled): (1) the wrong-recipe negative in TestF43Create mutated `Lo`, which only PCG64
reads, so on Philox it was a no-op that published successfully; changed to `Off++` and the Create run repeated
(`held-create.postfreeze.log`; the failed pre-fix run is kept as `held-create.log`). (2) `F43_REFUSE` env selector
added to run the refusals once. (3) `code/pcmpred.py` (authentic numeric predictor) written after the freeze.

## Part B details

- CPU per held version, gen-hot (gen arm adds LZRC framing): generation 12-104 ms, matching 50-426 ms, proof
  19-140 ms, encode 4-290 ms hot; cold framing 15 ms -> 1.85 s (300k) and 5.3 s (2M) with no allocation gain on
  random bases. Validation of inputs (proof = full regeneration + digest) is 20-140 ms per 10-13 MB.
- Residual formats (`code/residfmt.py`, `raw/held/held-resid.log`): best standalone sparse patch is 1.1-2.5x
  smaller than XD; a word-SUB transform wins only for the dense numeric shift (framp32-allulp: 1 052 B xz vs XD
  not admitted). Byte-XOR and plain compression never beat SUB/patch.
- Access: counter-based generators are page-local (first touch ~2x cdc at low density, repeated range 22-56 us vs
  10 us). Full regeneration (MT) costs 306 ms per whole read and ~5 ms per 4 KiB range. A checkpointed MT would need
  2.5 KB of state per checkpoint; at one per 64 KiB that is ~240 KB for 6 MiB, more than the 86 KB the whole object
  costs (model, not prototyped).
- Dependency depth is 1 (every version points at the base, never chained); fan-in 4 (history) and 3 (xkey) share one
  272 B base record. Base pin retention: lifecycle below.
- Hot/mixed/archive: opt-arch equals opt; gen-hot equals gen on allocation within 17 KB except sparse300000 (+54
  KB) and is 2-6x cheaper in CPU at density. Archive framing buys nothing on random-base residuals.
- Local decode vs remote transfer (modelled): shipping a sparse3000 object costs 12.6 MB vs a 27 KB descriptor
  (direct creation) or 24 KB envelope; at 100 Mb/s that is ~1.0 s vs ~2 ms + ~30 ms regeneration. A bundle today
  exports expanded bytes (below), so the transfer saving is not realised by the engine.
- Authentic numeric data: the LibreOffice PCM order-1 predictor saves 3.5% under xz and loses under deflate; the
  v1-v0 sample residual (156 KB xz) is no better than ordinary delta. Authentic numeric data here offers no
  generative opportunity.

## Part C: creation seam and lifecycle

Direct creation (`labGenCreate`, descriptor = recipes + pieces + patches + size + SHA-256 + content type, bounded
to 4096 pieces, 1M patches, authWindowMin bytes, no producer programs): sends 26-300 KB instead of 6.3-12.6 MB
(2.6 MB at 300k edits), assembles and checks the digest, takes CDC refs without writing chunks, then commits the
same manifest and authority record that upload+adopt produces (final allocation identical). Wrong digest, wrong
recipe, out-of-range/unsorted patches, bad base index, piece past base, size mismatch, oversize: all refused with
nothing visible. Interrupted at before-manifest or before-record: object never visible, orphan base record
reclaimed by maintenance; 49 KB of CAS residue remains after 4 passes (offline compaction removes it).

Lifecycle (`raw/held/held-life.log`, 4 versions sharing one base): delete v0 keeps the base (live v1-v3); revert of
v2 rematerialises it as ordinary bytes (12.7 MB, revert does not carry the representation); deleting all versions
plus history prune reclaims the base record (114 688 B left = floor + directory pages). Deleted versions keep the
base pinned until history is pruned. A bundle exports 43.0 MB of expanded chunk bytes for a 205 KB store and imports
as ordinary data (47.7 MB). Old binary on a residual store: refuses to open ("requires gensrc-v1", exit 1); patched
binary verify -deep OK.

## Losing situations

- Dense residuals: >~1% scattered changed bytes (H1 fail), 50% cover (saves only the untouched half).
- Dense numeric reinterpretation (ulp shift, rescale): admission refuses; a word-SUB transform would win but is a
  new residual descriptor and a single synthetic case.
- Forward-only generators (MT19937): 43-48x first-touch latency, ~75 MB/s; checkpoints cost more than they save.
- Small sparse residuals: XD is up to 2.5x a compact patch (absolute cost 10-15 KB, dominated by the base record,
  manifest and directory pages anyway).
- Cold/archive framing on random-base residuals: seconds of CPU, no gain.
- Optimizer plan cache: ~176 KB per optimized object makes gen+opt worse than gen and opt worse than cdc on
  incompressible data.
- Loose envelope pieces: large envelopes are stored as loose chunk files and directory fan-out roughly doubles
  their allocation (sparse300000: 775 KB blob -> 1.29-1.99 MB allocated). Engine-wide trait.
- Transfer: bundles expand; revert expands.
- Authentic data without a producer recipe: nothing to compose.

## Recommendation

Adopt composition only as an explicit, producer-opted path on top of F42's gensrc base: existing XD delta envelope,
hot framing, counter-based generators only (PCG64, Philox, SplitMix, ramps/records), the 10% admission rule, and
direct creation through a bounded finite descriptor (digest, length, recipes, pieces, patches) that commits the
same records as upload+adopt. Do not add a new residual descriptor: XD is within 1.1-1.9x of the best patch except
at small absolute sizes. Do not offer MT19937 bases for range-read workloads. Before productising, fix the
envelope-piece packing and plan-cache size (both general engine costs) and make bundles/revert carry the
representation, otherwise the economic boundary is ~1% scattered residual density and the transfer win stays a
model.

## Thin spots

Authentic numeric data is small (one 4 MB PCM file; UCI datasets unreachable from this sandbox). MT checkpoints
and remote transfer are models. Cold reads are in-process cold (fresh store open), not page-cache drops. Objects
are bounded by the 32 MiB lab limit; windowed ZW3 is single-base and was not exercised. Reads were measured on 5
workloads, not all 19.

## Files

`FROZEN.md` spec; `code/corpus.py` workloads; `code/residfmt.py` patch formats; `code/pcmpred.py` PCM predictor
(post-freeze); `code/summ.py` table builder; `code/zeros3_f43lab_test.go.txt` harness (TestF43Run/Create/Life/
Reads); `patches/f43-genresid.patch` engine lab code; `raw/held/*` scored logs; `raw/dev/*` exploration.
Reproduce: apply F42's patch then this patch at the pin, copy the harness as `zeros3_f43lab_test.go`,
`go test -c -tags f42lab,f43lab`, run with `F43_CORPUS=<corpus.py output> F43_OUT=<dir> -test.run TestF43Run -test.v`.
