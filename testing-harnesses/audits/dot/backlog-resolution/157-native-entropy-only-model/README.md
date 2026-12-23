# 157: Entropy-only model snapshot economics

F15-I018. Native DF139 engine 93e4d6b121baf1c85a95bea369802a5ec3e09c7c, owner 8c8941471b643db3f833a6246fb3f0795041c396. Motivation: [RFC 8878 §5](https://www.rfc-editor.org/rfc/rfc8878.html#section-5) separates Zstandard formatted dictionary's entropy tables and content; [Zstandard zdict.h](https://github.com/facebook/zstd/blob/dev/lib/zdict.h) describes trained copies with both statistical and match history. This experiment models a distinct native LZRC probability snapshot only, not a claim of Zstandard interoperability.

Use actual native range encoder/decoder on real historical source, CLDR/CRD and ELF 64 KiB records, 16 training blocks and 32 distinct held-out blocks per family. Owner native pack dictionary selected on the actual pack contents for a fair in-pack reference; experimental alternative trains COVER on the disjoint training records. Serialize exact native probability deltas in declared field order, compressed with native DEFLATE. Independently reconstruct every probability in a reset model; reset state and repeat distances, no match window. Price two stored snapshots plus record overhead. Compare actual window-only and window+model controls using copy-priced trained window. All 32 holdout blocks in all measured arms compressed and decode to exact bytes. The 512 KiB training arm yielded no accepted native compressed dictionary stream and is not silently counted as zero-cost.

| Total modeled bytes incl. two copies | Source | CLDR/CRD | ELF |
|---|---:|---:|---:|
| Reset | 607221 | 128448 | 832374 |
| Native selected | 576587 | 89119 | 819711 |
| Window only 32K | 590047 | 92948 | 838500 |
| Window + model 32K | 583693 | 90499 | 828295 |
| Model only 32K | 604006 | 128739 | 829060 |
| Model only 128K | 603482 | 128759 | 829236 |

Model-only costs 2,157–5,720 bytes per serialized 128 KiB trained snapshot before two-copy overhead; source saves only 0.62% vs reset, CLDR loses 0.24%, ELF saves 0.38%. All lose against current native selected context, by 4.7%, 44.5%, 1.2% respectively at 128K. The 32K window+model held-out CLDR arm gets close to native byte cost (1.55% larger) with substantially lower measured encode CPU in this single run, but this is a training/selection observation, not a timed stable production win and excludes selection CPU in both arms. The existing native selection won all measured total-byte families.

Held; no new snapshot codec or format. A model-only context for genuinely diverse records sharing statistical rather than substring structure needs independent corpus evidence, stronger training than one serial COVER stream, exact versioned serialization and lifecycle economics. Reproduce Go 1.27 exact source, ZEROS3_LZRC131_ROOT, GOMAXPROCS=2, TestBacklogEntropy157 with code files. Full raw encode/decode/training timings and fixture hashes retained.
