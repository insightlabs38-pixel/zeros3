# MA3455: measured native signed-stream scratch on both peers
Real authenticated transfers, five paired ordinary rounds per arm.
Combined sender/receiver allocation per stream:

| Shape | Stock | Bound both |
|---|---:|---:|
| Tiny raw | 583 KB | 52 KB |
| Mixed raw | 1.15 MB | 0.89 MB |
| DEFLATE wire | 1.13 MB | 0.59 MB |
| Full-size raw | 1.67 MB | 1.67 MB |

Both independent arms reduced allocations; the full-size raw
control kept the old maximum. Timing generally favored the tiny
cases but was not a universal result. All stored logical bodies
and original signed refusal/verified-prefix controls passed both
native lanes. MA3465 gates the clean transport patch. MA3456 tests
decoded buffer reuse (not counted here) independently.
