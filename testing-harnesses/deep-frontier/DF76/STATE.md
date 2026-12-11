# DF76 state

- Owner token: 
- Role: even owner — DF76 candidate (LZRC range coding and parse efficiency); DF75 integrates
- Baseline: research/next 6a060cad098a2347326645d02fff33bf072a0d93 (DF73_COMPLETE DF74_COMPLETE DF73_DF74_INTEGRATED)
- Lease: released (DF76_READY)
- Checkpoint: DF76_READY candidate 32def6f321cc409031e090c5ef8418f92b3ce6f4 on baseline 6a060cad098a2347326645d02fff33bf072a0d93.
- Integrator notes: zeros3.go §4b2 only (decoder, lzrcWorthTrying/lzrcRepeats, parse tail/emitOp) plus the source map; regenerate rgProducerSums/rgProducerSource from combined source (DF76 changes kinds O, P); TestDF51EncoderGolden pins the DF76 encoder digest; zeros3_df76_test.go is new.
- Remaining: none for DF76; integration by DF75.
