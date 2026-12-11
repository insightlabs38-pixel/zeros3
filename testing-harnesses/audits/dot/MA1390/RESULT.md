# MA1390: when LIST scratch should not follow a cache sample

Signed test on the same two rich-metadata pack fixtures as MA1388, with response reuse held on. Control eager scratch, an eight-sample fully-warm skip, and allocation deferred until the first eligible miss. Per-fixture verified cache occupancy 0%, 50%, 90%, 100%, plus a stress control priming only the eight sample positions. All 210 timed signed responses and their warm-ups were identical.

- Both alternatives removed about 4 KiB per response when all 1,000 manifests were genuinely HEAD-cached. Time did not reliably improve in both fixtures.
- Priming only the eight samples fooled the early skip into bypassing scratch for the other 992 entries. Median allocated bytes rose 201 KB→1.25 MB (repeated metadata) and 200 KB→2.17 MB (opaque). The sample-based warm fallback is rejected.
- Lazy allocation doesn't make that decision, but had mixed elapsed times and higher measured allocation in the sparse priming stress case (~233–235 KB). The 4 KiB fully primed saving alone does not justify selecting this implementation. Preserve MA1375 / MA1386 unchanged.
