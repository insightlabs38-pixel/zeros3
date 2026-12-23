# 153: Bounded private scratch for small primed XD programs

F15/D47 context reuse and decode-memory follow-up on exact DF139 owner `8c8941471b643db3f833a6246fb3f0795041c396`, engine `93e4d6b121baf1c85a95bea369802a5ec3e09c7c`. The existing decoder returns a suffix that retains an entire dictionary backing allocation. For dictionary sizes 8–32 KiB and decoded programs no larger than that dictionary, borrow a bounded 64 KiB private decode window, return an independently owned exact program and clear the used scratch on success or error. All other lengths retain the original implementation; no change in format, validation or model.

Reproducible same-binary paired benchmark from two actual historical source files and two exact corresponding ELFs, 4 MiB of each. Native XD encoding yields 64 actual frame programs per family; exercise 32 qualifying genuinely primed payloads and 16 unprimed controls each. Independent original native operations and target fragments checked, primed recoding uses the existing native base descriptors and LZRC encoder. Concurrent outputs and retained result ownership checked in the final test.

| Lane | Original median ns/op | Candidate | Original B/op | Candidate |
|---|---:|---:|---:|---:|
| Source, primed | 33,409 | 35,331 | 25,512 | 1,642 |
| ELF, primed | 232,846 | 234,359 | 37,088 | 8,454 |
| Source, unprimed | 32,852 | 40,784 | 1,300 | 1,300 |
| ELF, unprimed | 281,523 | 274,096 | 9,264 | 9,264 |

94% and 77% total allocation reduction in eligible programs, with a 5.8% source and 0.6% ELF measured wall cost. Unprimed path is source-identical and measured timing is noisy. No throughput claim; this is a narrow allocation/residency win. No blanket pooling of larger outputs or dictionary references.

Reproduce using Go 1.27 and pinned input hashes in raw/source.sha256, set ZEROS3_LZRC131_ROOT to the corresponding fixtures root, then run `go test zeros3.go zeros3_backlog_primed153_test.go -run '^TestBacklogPrimed153$' -v`. Original per-frame oracle and exact concurrent decode in the source. Independent replay hash 59ab52a0e5bd0c618e3096d54b2138cfeab5b3d3.

Accepted independently: ordinary paired panel, final compiled producer identity, strict retire-all focused suite and race panel (including concurrent result ownership) all passed. Source map and native producer fingerprints regenerated with the pinned owner helper; no cumulative integration.
