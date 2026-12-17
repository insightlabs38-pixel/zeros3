# DF51 design

## Adopted (zeros3.go; no format change, no persistence, no new retention)
- **D51-D1 literal-price memo and lazy node reset (LZRC encoder).** Within one parse segment the adaptive model
  is fixed (emit updates it after the parse), so the price of an unmatched literal is a function of (previous
  byte's top bits, byte). `lzrcEncoder.litMemo/litStamp` cache it per segment; `litGen` advances every parse and
  a wrap clears the stamps. Node k relaxes only k+1..k+273, so nodes are reset to unreached just ahead of that
  frontier instead of all 4096 per segment: a segment a long match closes early no longer pays for the rest.
  Prices, tie-breaks and output are unchanged (byte-identical streams on every dev input).
- **D51-D2 probe-coding reuse.** DF33's selection trial-codes a probe (each probed record's first block) with
  every candidate dictionary. An LZRC block is a pure function of the dictionary bytes, its model, the block and
  its limit (`encodeBlock` restores the dictionary-only match finder and model per block), so the winner keeps
  its probe codings (`packDict.trial`: block SHA-256 -> coded block, nil = did not shrink; `trialLog` binds
  the block size). `encodeNative` takes block 0 of a record from there when the digest, block size and
  dictionary object match; everything else codes as before. Lifetime: in-memory, attached to the dictionary of
  the pack being staged and dropped with it; a kept (DF46) dictionary never carries codings; losers' codings
  are released when stage 0 drops them. Publish still decodes and digest-checks every record; repair and deep
  verify never see the map. Bound: <= probe bytes (2 MiB) per winner; transient <= candidates x probe.
- **D51-D3 staged trials.** With >= 8 probe blocks, every candidate codes stage 0 (every 4th probe block); a
  candidate codes stage 1 only if its stage-0 net is within 1/32 of the batch's estimated no-dictionary coded
  size of the best stage-0 net (no dictionary and a kept dictionary always continue). DF33's rule then picks
  among survivors on all blocks. Choices are deterministic; they can differ from full trials (dev: 0 of 111
  batches by probe net; one DF33 fixture picked a dictionary that stores 3.6% less of the actual batch).
  Codings are kept per candidate index; a missing candidate (DF23's sample can be nil) is not coded. The
  first frozen engine a9881da2 keyed them by dictionary pointer, so two nil candidates wrote one slot list
  concurrently (race lane attempt 1; identical bytes, no output effect); e240c249 is the fix.

## Rejected (code/lifetime-cover.patch, base fb8e100d)
- **Lifetime-aware COVER (D47-I1):** dictionary bytes restricted to 16-byte windows that >= h distinct sample
  records hold (hash screen, exact 64-bit refinement, cut points so DF33 suffix sizes never split a window).
  DF47's all-or-nothing live cover needs every window to survive; at ~11% record death per epoch a window with
  2 holders rarely survives across ~1000 windows, so only h >= 4 kept dictionaries (gnet h4: 5-6 of 6 rewrites
  kept vs 0, CPU 0.64-0.72) and that costs first-pass bytes: gnet +1.7%, tool +2.5%, synth small text +14%
  (+24-28% over 8 epochs). A bounded hybrid (shared candidate wins within 1-2% of the best) seldom wins and pays
  for an extra selection and for losing DF47's dead-first screen (which refuses every shared dictionary by
  design): gnet 1.03-1.13x, logs 1.58-1.80x CPU (exact live-cover feed 20% of CPU on repetitive JSON).
- **Proxy-ranked trials:** shallower match finder (depth 4/2/1, nice 24/16/12) ranks candidates, full trials for
  the top K. The parse, not the finder, dominates: proxy + leaders cost 0.91-1.44x of full trials, with regret.
