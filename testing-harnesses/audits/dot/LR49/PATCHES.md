# Patch manifest

Base is explicitly closed DF40 71441eebdf2d614abc7c912fd19a150460d65c1b; all source modifications are in zeros3.go. No formats, policy defaults or public interfaces change.

- selected.patch: tested combined conservative bound, sequence shape check and immutable prefix reuse, with ordinary replay separated by compile-time shape. Experimental integration candidate, not installed in engine.
- bound.patch and alias.patch isolate mechanisms for reproduction. They overlap; use selected.patch for combined behavior.
- combined-unspecialized.patch is the intermediate experiment. Do not deploy it merely for the fast-loop gain; it does not keep ordinary replay free of probe checks.
- The intentionally over-narrow mutation exists only in the paired test generator, never in any candidate patch.

SHA-256:
b7d3613997f82ee79256570094b29292bccbdbdfc909c2d99963fb89e8e4465d  patches/alias.patch
4f0cab0f9ff571849fda85321b9ef83d7b98c52aab1e78e436c12f664c6fdfce  patches/bound.patch
ea5bd095ff4bd2b9baa8b904ec93e30dbbc6b044d0b1a2d3c5c1069d4e80665d  patches/combined-unspecialized.patch
0bf42e3b5bc2945204e7cf9f87299f07b612f4a8416887d4a239a15b81dbdd90  patches/selected.patch
