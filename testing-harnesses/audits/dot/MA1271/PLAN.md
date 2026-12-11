# MA1271: price a small-class fast path after a wide burst

MA1268 showed that full-first reduces idle heap on a real shape-changing
sequence, but still allocates more overall. Add the combination that clips
only short payloads and first reuses an available full buffer. Test
short-first, wide-first and short-only phases on the same authenticated
native pack fixture. Keep real source hash, charge and wire controls.
Compare both old clipping policies; no production default unless a
narrow compromise adds value on the holdout.
