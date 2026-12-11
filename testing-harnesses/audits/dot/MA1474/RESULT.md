# MA1474: validated preset-cache misses under a scaled native capacity

Sixteen verified pack paths (two native pack sizes) enter an eight-entry test cache. Replay FIFO, LRU, SIEVE-shaped eviction, and LRU with bounded second-touch admission **only once full**. Each of 36,864 native dictionary results matched the independently verified value for its path. Counted ReaderAt bytes are actual layout validation plus dictionary payload, not device I/O. Preset data/validation unchanged.

Compared with FIFO, full-only second-touch LRU reduced median miss bytes about 51% on scan pressure, 79% on cyclic 9-over-8 pressure, and 27% on a shifted trace. All policies had six startup misses in the fitting control. This avoids the fitting-cache startup penalty in the earlier always-second-touch model, but scaled capacity and controlled traces are not a production verdict. Test the full native 64-context limit and reuse beyond the ghost history before recommending a policy.
