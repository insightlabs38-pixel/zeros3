# DF107 future ideas

* **Bounded-reach Zstd rank coding as a priced encoder choice.** The encoder can write a match whose source is
  farther than R bytes back as a raw offset instead of a model rank (readers already decode raw tags, so no
  format change); a restart then indexes at most R bytes of history. Measured on zstd-1.5.7.tar.zst (one
  version, `raw/micro-zst.txt`): units +4.6% / 4 KiB range 28 ms at R = 1 MiB, +10% / 19 ms at 256 KiB, +17% /
  13 ms at 64 KiB, against 61 ms at the incumbent and 1.75 ms (+34%) for explicit sequences. It is a bytes-for-
  latency trade, so it needs the store's read weighting (or a measured range-read workload) to decide, per
  object, which R to use; it should not be a global default.
* **Window-independent model hash for new Zstd recipes.** At R = 64 KiB the remaining restart cost is zeroing
  the window-sized hash head (16 MiB for an 8 MiB window); a recipe version whose model hash width follows the
  coded reach would remove it, but needs a format fence.
* **Epoch-stamped pooled match-model tables.** Restart tables could be reused without zeroing by offsetting
  stored positions per use (stale entries then fall below the history base and end the walk); exact, but it
  retains tens of MiB per pooled model, so it only pays with a memory budget of its own.
* **Two-stage parallel whole-entry replay.** F34's parallel pieces cost 1.6x on whole entries because every piece
  repeats a 128 KiB warm-up. A design that decodes tokens of all units in parallel and writes bits serially
  (rapidgzip-style) would not repeat warm-ups; untested.
