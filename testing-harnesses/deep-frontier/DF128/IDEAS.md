# DF128 ideas (beyond this mission), ranked by expected effect and evidence

1. **One sampled pass over a new content, at ingest.** Every new content is read, decoded and hashed again by its first slice for
   three things: 16 sketch features, region fingerprints and compressed chunk prices. Ingest already has the bytes in
   hand, scans them for chunk boundaries and compresses each chunk. A store that recorded fingerprints and prices then would
   leave a slice only matching and encoding. It needs a place in the manifest or pack index (a format revision), and a rule
   for contents that never see a slice. DF126's idea 3 (one bit per chunk) is a part of it.
2. **Whole-read prices from footprints.** After this batch the solver is the largest single part of an online slice (14% of its CPU
   on the dev lifecycle, 90% of that in `wholeCost`). A whole read of an option over a chunked base always touches the same
   base units: that set could be computed once per (option, base option) and merged, instead of walking every COPY for each
   selection tried. DF95 rejected merging spans per read; this would merge per option.
3. **A trial that stops early.** Estimates cannot rank trials (README, negatives), but an encoder that sees its frames' running total
   can stop once storage alone exceeds the target's best feasible option. It is exact only if the read price of the losing
   option is bounded from below, which the read model does not offer today.
