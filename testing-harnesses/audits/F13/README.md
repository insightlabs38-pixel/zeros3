# F13 · Competitive positioning and unexplored storage architectures

**Verdict: LIMITED.** Source e8e86c5 (DF27 close); conclusions recheck clean
on research/next 57b83ea (DF28 does not touch the piloted paths). No CRITICAL
or HIGH finding. One MEDIUM: a published comparison overstates ZeroS3's lead
over restic about fourfold.

## Where ZeroS3 stands (equal contracts)

- Its reuse unit (gear CDC 16/64/256 KiB) matches desync and Hugging Face Xet;
  restic, Borg and Kopia reuse at 0.5-8 MiB. Its verified small reads
  (64 KiB LZRC blocks, 16 KiB raw pages) are finer than SOCI's 4 MiB spans
  or eStargz's per-file members. Format-aware exact reconstruction has no
  counterpart in any system examined. [CONTRACTS.md](CONTRACTS.md)
- At equal 64 KiB block geometry LZRC is within 1.2% of LZMA-6 and ahead of
  zstd-19 (F9 receipts, reused).
- Earlier comparative claims need restating (F13-001..004): C19's restic
  figure of 1,384 KiB is 76% empty repository; marginal bytes are restic 328
  vs ZeroS3 integrated ~280 KiB, not 1,384 vs 316. MinIO ran with compression
  off (1.04x logical). Backup fixtures (1.2-16 MiB) sit at or below those
  tools' chunk sizes. Nothing has been re-measured since C19 froze 519f53b.

## Highest-value opportunity, piloted on the engine's own codec

Prefix fetch (F13-005): record where the range decoder stands at each 16 KiB
of plaintext, and a small cold read fetches and decodes only a block prefix.
On 69 MB of authentic and synthetic inputs in engine CDC records, with every
block and 84,883 truncated-stream prefixes decoding exactly:

| 4 KiB cold read | Page bytes | Exact bytes | Decoded | Stored |
| --- | ---: | ---: | ---: | ---: |
| Today, 64 KiB blocks | 28,915 | 11,843 | 60,590 | 15.01 MB |
| Prefix fetch, 64 KiB | 25,245 (-12.7%) | 8,174 | 40,002 (-34%) | same |
| Prefix fetch, 128 KiB | 28,641 (-0.9%) | 11,570 | 60,741 | -1.69% |
| Whole blocks, 128 KiB | 35,620 (+23%) | 18,549 | 102,111 | -1.69% |

It needs only a local read-index v2 (checkpoint offsets plus compressed-page
hashes, about 0.07% of logical bytes); remote objects stay as they are, and
128 KiB blocks are already legal in the format.

Economics (F13-006, model on these traces with list prices fetched today):
where bytes are billed, 16 KiB page rounding makes a 4 KiB cold read move
2.4x the bytes it needs; prefix fetch cuts $ per cold read 11%, and 4 KiB
pages would cut 44% more. Where only requests are billed, none of this
matters and 128 KiB blocks are a free 1.7% storage saving.

## Roadmap and negatives

Ranked in [ROADMAP.md](ROADMAP.md): 1 prefix fetch (DF29-31), 2 128 KiB cold
blocks after it, 3 price-aware page size, 4 an equal-contract competitor
re-baseline before any release positioning, 5 a large-object chunk class
(DF32+, weak: the locator already costs 0.05%). Measured negatives: 256 KiB
and 1 MiB blocks, 32 KiB blocks, 4 KiB checkpoints (F13-007).

## Exclusions

No competitor re-run; P1 models the remote path rather than running it;
partial-block authentication designed, not implemented; Git LFS, SeaweedFS,
Garage and RustFS internals not examined; AWS and R2 prices unreachable;
zstd/Brotli not re-run (install left to the owner). Full suite NOT RUN; no
engine change. [Findings](FINDINGS.tsv) · [Method](METHOD.md) ·
[Reproduce](REPRODUCE.md) · [Raw](raw/) · [State](STATE.md)
