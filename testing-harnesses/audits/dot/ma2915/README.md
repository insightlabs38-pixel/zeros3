# MA2915 · Hold caller scratch for tiny authority record reads

A 192-byte caller buffer was exercised by all 512 small grouped
reads per candidate batch; no wide or non-authority read used it.
All 21,504 signed responses matched; both CRCs and retry behavior
remained present. It removed about one allocation per small read,
but only 0.4% of total signed allocated bytes. Paired median CPU
and wall were 7.2% and 6.3% higher (2/7 wins). Wide was around
parity. The no-authority control sometimes appeared faster despite
zero borrowed frames, so fine timing attribution is limited.

The scoped allocation result is real, but there is not enough
end-to-end upside to add the scratch path. Retain the experiment
and preserve default ownership. Reproduce with `bash ma2915/run.sh`.
