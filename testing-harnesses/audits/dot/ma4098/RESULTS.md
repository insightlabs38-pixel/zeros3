# MA4098: longer tensors retain the sparse-win / dense-cost split

Three native fixtures with two actual 2 MiB tensor slices each.
OLMo base and Pythia are F32, OLMo Instruct is BF16. Compare five
serialized plane widths, all on ext4, with the same format rule and
verified original bytes. All 435 signed whole/range replies matched
per ordinary and race pass. Every width used 4,218,880 B of allocated
blocks. Codec-source bytes and allocated blocks matched across the
ordinary and race receipts.

| Fixture | Width | Edge bytes / default | Scattered bytes / default | Dense bytes / default | 2 MiB wide bytes / default |
|---|---:|---:|---:|---:|---:|
| OLMo F32 | 16 KiB | 0.200× | 0.355× | 1.061× | 1.111× |
| OLMo F32 | 64 KiB | 0.433× | 0.528× | 1.305× | 1.131× |
| OLMo Instruct BF16 | 16 KiB | 0.614× | 0.658× | 1.094× | 1.005× |
| OLMo Instruct BF16 | 64 KiB | 0.756× | 0.737× | 1.018× | 0.911× |
| Pythia F32 | 16 KiB | 0.362× | 0.311× | 0.849× | 0.800× |
| Pythia F32 | 64 KiB | 0.370× | 0.466× | 0.914× | 0.830× |

Relative to 256 KiB codec-source bytes, not device reads or latency.
At 16 KiB, scatter bytes fell 34–69%, but the same F32 dtype has
opposite dense and wide behavior in Pythia vs OLMo. The old 64 KiB
compromise does not generalize: OLMo F32 dense rises 30.5% and wide
13.1%. Keep the stock window. Changing physical verified record
size independently (MA4122) may give a better control, but it must
earn any storage/candidate recommendation on its own.
