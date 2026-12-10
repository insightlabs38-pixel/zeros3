# MA871: immutable SST plan caching is sharply conditional
DF63 + MA866 parse-once baseline. Reusing derived plans in the existing shared cache gave exact source bytes for all **5,376 timed native ranges** (7 interleaved pairs × 6 panels × 64 reads). Results are ratios, candidate / baseline; no network savings inferred.

| Read-cache budget | One repeatedly read wide table CPU / allocation | Eight interleaved roots CPU / allocation |
|---|---:|---:|
| 2 MiB | .929 / 1.000; 0 hits | 1.006 / 1.000; 0 hits |
| 8 MiB | .224 / .221; 64 median hits | 1.750 / 1.527; 3 median hits |
| 96 MiB | .238 / .221; 64 median hits | .353 / .310; 64 median hits |

At 8 MiB on mixed input, typed entries displaced the ordinary cached objects (8 → 4), then often missed themselves. At 96 MiB the eight ordinary objects stayed, but typed storage charged an additional 9.12 MB. Charge was conservative, including the raw backing capacity and nested arrays; charged bytes are not an RSS measurement. Cache entry refusal explains the 2 MiB control, not a speed effect. **Hold default insertion.** A bounded admission policy that checks crowding and preserves ordinary parsed objects deserves a separate benchmark with changing hot roots, not extrapolation from the solo lane.
