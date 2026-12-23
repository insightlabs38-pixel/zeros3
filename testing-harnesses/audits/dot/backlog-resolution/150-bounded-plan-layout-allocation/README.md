# 150: Bounded native plan-layout array reservation

D42-I6 adjacent planner cache allocation, DF28 exact geometry. Exact owner DF139 `8c8941471b643db3f833a6246fb3f0795041c396`, engine `93e4d6b121baf1c85a95bea369802a5ec3e09c7c`. Existing varint counts are bounded by remaining bytes and individual records validated. For small arrays (<=4096 entries), reserve their exact additional count at once; larger arrays keep their original incremental growth path. No limit on valid layout size, no entry format, geometry, parsing/validation or producer semantics change. Existing append semantics including a nonempty destination and empty arrays remain exact.

Actual six historical source/ELF 4 MiB ZW2/ZW3/ZW3r native graph layouts; fully decoded target source bytes checked, each native serialized layout roundtrips to exactly the original headers, units, copy spans, dictionary spans/lengths and serialized payload SHA. Additional prefix/empty/dictionary controls. Six x40 same-binary rotating old parser/new parser comparisons.

| Cohort | Legacy B/op | Candidate B/op | Allocations old→new | Median ns/op old→new |
|---|---:|---:|---:|---:|
| source ZW2 | 113,232 | 47,112 | 22→3 | 49,191→32,802 |
| source ZW3 | 113,232 | 47,112 | 22→3 | 42,194→31,419 |
| source ZW3r | 113,232 | 38,920 | 22→3 | 133,335→37,034 |
| ELF ZW2 | 4,946,512 | 4,940,392 | 34→26 | 1,491,861→1,357,839 |
| ELF ZW3 | 4,946,512 | 4,940,392 | 34→26 | 1,418,040→1,434,390 |
| ELF ZW3r | 3,848,784 | 3,842,664 | 33→25 | 1,027,961→1,103,356 |

Small actual layouts allocate 58–66% less; large similar bytes and fewer allocations. Wall medians noisy, no broad throughput claim. Initial bounded-prefix reserve for all large arrays was rejected after actual ELF +2–3.5% allocation and mixed elapsed; final policy keeps previous large growth and 6.1KB saving from smaller associated arrays. Actual native three-version warm/no-cache/cold optimization plan identical, six warm option hits, deep verify. Benchmarks follow Bakhvalov's [microbenchmark](https://github.com/dendibakh/perf-book/blob/main/chapters/2-Measuring-Performance/2-6%20Microbenchmarks.md) and [source tuning](https://github.com/dendibakh/perf-book/blob/main/chapters/8-Optimizing-Memory-Accesses/8-0%20Source%20Code%20Tuning%20For%20CPU.md) guidance: measure actual input/path and avoid extrapolating a small working-set result to the complete application.

Reproduce Go 1.27 pinned source with independent patch and test files, set ZEROS3_LZRC131_ROOT to source.sha256 inputs. Run `go test zeros3.go zeros3_backlog_layout143_test.go zeros3_backlog_heat93_test.go zeros3_backlog_plan149_test.go zeros3_backlog_layout150_test.go -run '^TestBacklog(Layout150|Plan149Native)$' -v`. Independent exact replay hash in raw. No cumulative work.

Final accepted independently. Original and final normal panels, actual native warm/no-cache equivalence, strict-retire, targeted race and exact producer identity all pass. Exact patch replay is byte-identical to tested blob 74c9c2068a1561b15c8af60cc9ebc8c36775c9fd. No full campaign gate.
