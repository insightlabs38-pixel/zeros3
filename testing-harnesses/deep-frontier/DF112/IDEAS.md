# DF112 ideas (beyond scope)

- Exact zstd block replay is the gate for zstd SST (and zstd members of splice): ~145 ns/B and ~1.1 ms per 4 KiB
  block measured, against a 27% storage gain (22.3 -> 16.2 MB, d-sst-zfull). Shared per-table replay setup or
  checkpointed encoder state would decide whether the admission bound can rise; it needs a zstd SST replay price.
- Online packing/compression of loose pinned chunks left beside strong-policy representations (s2 17-18 MB vs
  8 MB compacted on d-sst-ckpt and h-sst-univ) belongs to physical tier policy.
