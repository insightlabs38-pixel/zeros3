# DF16 frozen confirmation protocol

Frozen before any held-out measurement. The seven confirmation families in
`fixtures.tsv` were fetched and hashed only (acquisition A recorded the
digests, acquisition B re-fetched in reverse order and matched all 21
objects: `raw/fetch-confirmation-*.tsv`). None was used in DF12–DF15 or
in DF16 development.

## Selected architecture

Version-2 XD envelopes (`xd2` store feature), opt-in through
`AuthPolicy`:

- `DeltaDict`: each frame may be primed with a dictionary of up to
  32 KiB assembled from at most 16 byte ranges of the envelope's own
  declared bases, chosen by literal-gram coverage (greedy 4 KiB and
  8 KiB blocks, best 32 KiB window) and kept only when exact compression
  is strictly smaller including the descriptor.
- `DeltaDictWindow`: the same, limited to the single-window candidate
  (one contiguous base range per frame).
- `DeltaCoding`: each frame may shift-code copies (tag 2) and put its
  literals ahead of the op stream, when strictly smaller.
- `FrameAltSpan`/`FrameAltProgram` = 512 KiB / 32 KiB: the envelope is
  also encoded with that framing and the smaller kept.

Default framing (128 KiB spans), matcher, base choice and planner are
those of the DF15 `delta` lane. Defaults are unchanged; with every knob
off the envelope is byte-identical to version 1.

Development evidence (native, visible allocation against `delta`):
MDN −16.0%, M4 tar −6.3%, grep tar −1.9%, SQLite .so −5.9%, emoji JSON
−10.4%, emoji DB −12.3%, BusyBox −1.3% for `delta-dict-coding`; warm
4 KiB p50 between −27% and +28% of `delta` where `delta` stored a delta
(SQLite .so: `delta` stayed CDC, P made it a delta at +59%); cold-context
4 KiB reads up to 2× slower because dictionary ranges add base chunk
fetches.

## Lanes, in this order (reversed on acquisition B)

`cdc`, `delta`, `delta-coding`, `delta-dict`, `delta-dictw-coding`,
`delta-dict-coding`, `delta-dict-coding-alt`.

## Families, in this order (reversed on acquisition B)

`caniuse-json`, `typescript-js`, `sed-tar`, `sed-xz`, `libcurl-so`,
`caniuse-db`, `pythia-dedup`. `sed-xz` (compressed) and `pythia-dedup`
(56 MB checkpoints, above the windowed-codec threshold, so the XD
extensions cannot apply) are controls; the other five are the
compressible families.

## Measurements

`TestDF16Confirmation`, `GOMAXPROCS=2`, `ZEROS3_DF16_COLD=1`,
`ZEROS3_DF8_BUILD_MINUTES=30`, nothing else running: allocation at
visible, snapshot and pruned states; signed whole, 4 KiB and 64 KiB
reads (cold isolation, two warm rounds); DF16 read-work receipts; peak
heap; optimizer CPU. Then `ZEROS3_DF16_REPLAN=1` on acquisition A for
`delta`, `delta-dict-coding` and `delta-dictw-coding`: survivor
allocation after retirement and after replanning.

## Decision rules

Candidate P = `delta-dict-coding`; control C = `delta`. Allocations are
visible-state `stat` bytes, acquisition A; latencies are the second warm
round's p50.

1. **Storage.** P ≤ C + 4,096 B on every family, and P ≤ 0.98·C on at
   least three of the five compressible families.
2. **Access.** On every family where C stores the newest version as a
   delta, P's warm signed 4 KiB and 64 KiB p50 are each ≤ 1.5× C's.
3. **Lifecycle.** P's pruned allocation ≤ 1.01·C + 4,096 B on every
   family, and P's replanned survivor ≤ C's + 4,096 B.
4. **Reproduction.** Acquisition B reproduces A's allocation within one
   4 KiB block in at least 95% of (family, lane, state) cells.

All four → retain the extensions as opt-in research functionality with
`delta-dict-coding` as the recommended research configuration. Storage
holds but access fails → report P as a specialized operating point.
Storage fails → negative result. `delta-dictw-coding` and
`delta-dict-coding-alt` are judged by the same rules as secondary
candidates; `delta-dict` and `delta-coding` are attribution lanes and
are reported, not judged. Every family is reported, including losses.
Production defaults are not changed by DF16 in any case.
