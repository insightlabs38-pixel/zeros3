# MA3026 · Split single-digest proof from the general ordered walk

MA3024 matched exact rows but still put an extra branch in
the ordinary long-prefix comparison. Keep the three-position
rejection. If it qualifies, prove repeated digest and exact
row equality in a dedicated prefix loop. On a mismatch, feed
the already proven prefix and summed bytes to the existing
general comparison, without rescanning the prefix. For
noncandidates, enter the original loop directly. Test
ordinary, real archive and matching-sample foil controls.
