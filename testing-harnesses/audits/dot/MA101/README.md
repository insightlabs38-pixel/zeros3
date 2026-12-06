# MA101: make managed reference spooling allocation-light
**EFFECTIVE.** No format, admission or source I/O policy change. The patch reuses fixed scratch for linear and sorted-spool headers and ordinary per-slot emission. Every borrowed token is consumed before the next reference. [Method](METHOD.md) · [Reproduce](REPRODUCE.md).
 
| Lane | DF41 | MA101 only |
|---|---:|---:|
| Linear spool, 65,536 writes + two replays | 196,652 allocs / 3.278 MB | 44 allocs / 0.132 MB |
| Multi-run sorted spool, 65,536 references | 262,541 allocs / 7.786 MB | 349 allocs / 1.493 MB |
| Real Loop Android DEX encode (7.86 MB) | 4,189,709 allocs / 205.64 MB | 356,432 allocs / 151.97 MB |
| Real Json.NET assembly encode | 799,697 allocs / 47.67 MB | 172,196 allocs / 35.11 MB |
| Real Immutable assembly encode | 336,684 allocs / 21.36 MB | 63,695 allocs / 15.89 MB |
 
Counts and bytes are local Go allocation medians, not retained heap or RSS. Linear spool CPU sample 9.15→4.67 ms and sorted 46.46→36.72 ms include temporary-file operations. On Loop, MA101 median encode 577→495 ms; MA100+MA101 gives 352,147 allocs / 143.29 MB, median 447 ms but one run 1,008 ms. Do not infer stable end-to-end throughput from those times.
 
**Exactness:** 21,003 linear and 21,003 sorted records, six actual spill runs, byte-exact run and destination files and two full checks per case. Both full native compositions independently passed 48 roundtrips, identical source/meta/ordered-component hashes against pristine DF41, including each released DEX/CLR file at six modes. Ordinary limit and phase errors, and I/O failure from a closed scratch file, are preserved. All QA is local.

Separate native Loop ablations: linear header reuse alone reached 1,314,751 allocations and 159.64 MB; per-slot scratch alone reached 3,231,391 and 197.97 MB. Timing in those lanes was too variable to rank the components. After combining, a profile sampled no linear spool header allocation sites. The next allocation concentrations were per-offset SHA-256 constructors and section readers.

Qualification: ten existing top-level managed lifecycle and historical wire tests; the two historical-wire tests and the direct spool controls also passed under race. Standalone build, vet and independent text-only application to active DF42 passed. No whole root suite, production or S3 claim.
