# MA116: CLR candidate-directory construction

**EFFECTIVE for whole codec allocation.** Select canonical streaming String hashing and bounded heap reservations; transfer freshly owned CLR candidate arrays, skip a redundant handle sort for provably ordered unique handles, and share identical ordered row sets. No stream, format, durable storage, cache default or general non-CLR constructor contract changed. [Reproduce](REPRODUCE.md) · [Preferred patch](patches/preferred.patch).

| Whole native operation | Allocated bytes, baseline → selected | Allocations, baseline → selected |
|---|---:|---:|
| Roslyn 4.14 encode | 143,001,888 → 113,652,096 | 187,422 → 93,529 |
| Json.NET 13.0.4 encode | 28,490,944 → 22,453,768 | 39,260 → 18,976 |
| System.Text.Json 10.0.4 encode | 28,912,472 → 23,354,896 | 41,555 → 17,548 |
| Roslyn 4.14 decode | 105,835,792 → 80,157,064 | 121,167 → 74,159 |
| Json.NET 13.0.4 decode | 20,535,120 → 15,546,176 | 25,601 → 15,411 |
| System.Text.Json 10.0.4 decode | 20,896,848 → 16,001,792 | 26,459 → 14,403 |

- **String stage.** Pass the original tag, varint entry length, entry bytes and varint suffix distance directly to the same SHA-256. Reused prepared immutable heap boundaries preserve the final logical entry and the scanner fallback. Hash alone retained the exact work charge and cut median stage allocation objects to 0.47% of baseline across 24 real inputs. Combined Roslyn String stage fell from 40,861→58 allocations; its retained index size is unchanged.
- **Heap and owned directories.** Right-size GUID and Blob inputs (opaque-only and all stages remain distinct). String reservation is only allowed when a conservative bound fits remaining identity work. Allow ownership transfer only for CLR-local arrays, with spare capacity bounded. Strictly increasing handles in a one-to-one index can use native binary search directly; duplicates and unsorted inputs keep full index semantics. The unchanged #US and generic paths serve as controls.
- **Row alias.** A second cold key uses the ordered nonempty table sequence, only after checking readiness for all included tables, even empty ones. The packing is injective for at most ten table IDs; wider sets stay on the normal cache. Keep original set keys for warm lookup. Alias alone reduced median retained row arrays 6.8%; combined reduced 14.4%. Roslyn cold row construction 13,497,968→6,634,200 B. These are index-array estimates, not max RSS.
- **Timing.** Matched sum of process user and system CPU across the three assemblies was median 0.958× in four pairs; same-base control was 0.994× in two. Treat the isolated stopwatch series as directional only. Roslyn encode wall median was slower in this small sample while decode was faster; do not advertise an unconditional throughput or latency win.
- **Proof.** All 168 candidate wire/identity/work rows matched for each of nine variants. 800 String boundary/work receipts, 380 class cases and 9,216 row-directory cells covered representation and readiness. Whole native receipts: 174 usual and 54 additional held-out after exact inverse, plus 42 selected native under race. Vet, standalone build and 13 scoped top-level tests passed. No full root suite or signed-service speed claim.
- **Next.** Continue at repCLCtx.Put/Get (DF42 line 138553) after the next literature investigation. Keep row list aliasing and allocated arrays as separate mechanisms in any later upstream comparison. Current preferred SHA-256 is 5eaccc3a20fe1ba448467e797a6ef86a3d628818eb693d01ff61b91c5b51ff0b, developed against closed DF42 plus MA115, not active DF43.
