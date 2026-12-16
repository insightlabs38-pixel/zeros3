# DF117 ideas outside this batch

- Cold-tier codec and historical read latency: under placement, cold historical reads are 2.5-2.8x slower at p50
  because placed history is encoded with the dense cold codec (lzrc/native dictionaries), and ~75% of placement pass
  CPU is that encoding. A per-tier codec choice priced by measured history read frequency (or a lighter codec for
  warm) is a coding-cost question for the codec line (DF120), not a placement order one.
- Remote economics of the 25% misplaced share: DF117 priced local allocation only. With remote offload, deferred
  history stays local longer; DF118's economic cleaner and offload hold should price that debt per object.
