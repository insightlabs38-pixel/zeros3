# MA337: reuse validated lowercase digest strings without re-encoding
A digest is still fully parsed and its declared length checked first. All valid decimal/lowercase hex bytes have bit 0x20 set; uppercase A–F do not. Check the eight portable little-endian words of the already-validated 64-byte string, then borrow the immutable lowercase spelling. Mixed/uppercase values take the original byte-to-hex path. No shortcut accepts a new value or reduces actual SHA/CAS verification.

- Exact split: 2,358 digest/length cases compare output bytes, spelling and original errors; all six uppercase letters at every byte position reject the fast route. Standalone stock input/output preserved for valid mixed case.
- At all-lowercase inputs, old normalization median **113 ns / 128 B**, A/A **124 ns / 128 B**. The simple `strings.ToLower` comparator was **206 ns / 0 B**; it saved memory but lost CPU. The selected word mask measured **37 ns / 0 B**. With 1/16 uppercase, selected **50 ns / 8 B**, vs 149 ns and 128 B stock (A/A 127 ns).
- 60 matched signed window observations in the four-arm confirmation: selected cumulative allocation 48.60–50.56 MB versus 56.01–57.91 MB stock, with exact 12 equivalents plus one commit and zero payload upload. Forced-GC live heap at commit was ~0.98–1.01 MB above baseline versus ~1.24 MB stock. Uninstrumented wall speed is not claimed. Preserve the slower simple-lower comparator separately.

Native digest, mutation, authority, bulk and restore targeted race passed. Standalone vet/build passed.
