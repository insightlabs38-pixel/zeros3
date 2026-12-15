# MA3478: matched LZRC slot reuse held on small timing signal
Normal and race both retained exact native encoded envelopes and
fully decoded bodies for primed history, relocated source and random
unrelated input. Dictionary generation rollover, DF76 pinned encoder
goldens and reference xz vector checks passed both.

Eight ordinary pairs in each shape: primed 10.19 -> 10.15 ms
(3/8 favorable); relocation 47.83 -> 47.14 ms (5/8); unrelated
126.15 -> 122.86 ms (5/8). The attempted changes remove duplicate
slot/head calculations, but the measured signal is too small and
inconsistent to select a production patch or assert a whole-command
speedup. Preserve the tested trial and exact receipts.
