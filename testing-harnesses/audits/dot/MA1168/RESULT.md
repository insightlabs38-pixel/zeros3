# MA1168: carry accepted compressor work through staging

**Decision: qualify on less synthetic corpora before selecting a patch.**
With the existing threshold and the independently verified ordinary hot
writer, the bounded test memo reused nine already encoded records, about
1.78 MB logical and 166,453 bytes charged, in both successful cohorts.
It does not skip verified source reads or final pack verification, and
does not apply within native, preset, blocked or parallel compression.

| Input | CPU median vs stock, four paired runs | Allocation median |
|---|---:|---:|
| Generated text | 0.858× | 1.009× |
| Text + incompressible tail | 0.844× | 1.006× |
| Rejected incompressible | 1.122×, only 2–5 ms per arm | 1.006× |
| Block compression control | 1.052×; zero memo hits | 1.000× |

The first two ran faster in all four pairs. Alternate arms used clones of
the same pre-rewrite store; all replacement pack IDs and the ordinary
probe/pack write counters matched, with 64 exact signed responses and
deep verification on reopen. The rejected case also had zero memo hits.
Charge is the bounded payload plus per-entry estimate, not measured heap.
No claim about default or parallel behavior until native holdouts.
