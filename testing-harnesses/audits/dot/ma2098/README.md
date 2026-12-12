# MA2098: when can a cached piece offset be elided?

Native DF81 geometry of four official archives per family (curl, nginx,
zstd) after normal object ingest, and four selected real changes per
family as actual delta envelopes. Every archive's CDC lengths sum to
the exact archive size; the delta test reconstructs each source byte
and asserts the authoritative cut list covers the encoded blob.

* All 12 full ingest archives have variable pieces (15–69 pieces).
* 11 of 12 tested delta envelopes are a singleton; the last one has two
  pieces. This is selected release-source evidence, not a fleet mix.

Do not implement general fixed-width offset arithmetic for variable
pieces. Evaluate the single-piece branch in the real reader, with a
variable-piece control, before keeping it. Run on the pinned DF81
workspace with the LR631 corpus and LR651 helpers as in run.sh.
