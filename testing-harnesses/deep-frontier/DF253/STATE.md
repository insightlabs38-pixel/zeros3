# DF253 state

- Status: **DF253_ACTIVE**. Contributor slot 2 of DF252-DF255; DF255 integrates, qualifies and publishes. Not the final qualifier.
- Owner token: df253-9cb35c3393db. Lease claimed 2027-01-01T12:06:12Z, expires 2027-01-01T16:06:12Z.
- Baseline pin: research/next 7498f738db0ae013e84d3e32864b54b44660912d (DF248_COMPLETE DF249_COMPLETE DF250_COMPLETE DF251_COMPLETE
  DF248_DF249_DF250_DF251_INTEGRATED, all leases released), engine blob c6317f4a.
  Gates there (DF251 raw/gate.txt): fast PASS 274 s, authority PASS 1346 s, each on its first run.
- Predecessor slot DF249: DF249_READY 735c655b, released, integrated in the pin. No recovery needed.

## Selected scope (a section of its own in zeros3.go, "cells"; DF255 numbers it at the merge)
- Cell index: k-means centres (deterministic, committed), 1 bit a dimension to route (RaBitQ), more bit planes of the same code to refine, exact distances from
  16zz10's blocks. Likely bounds route only; sure bounds (Cauchy-Schwarz on the stored error of the code) certify complete answers.
- raw/proto.txt: why not PQ (less room, but loses under distribution shift), anisotropic PQ, or 1 bit alone.
- For DF255: `least`/`most` of a distance from a code, sure or likely; pages by key with their digests, rows and radius known before they are read.
