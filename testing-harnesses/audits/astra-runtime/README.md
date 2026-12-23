# Astra | Native serving and resource execution

Research branch `audit/astra-runtime`. Use the original pinned engine and status in [STATE](STATE.md).
The only production file is `zeros3.go`. No change to storage, signing, publication or durability.

## Why start at the large GET

DF125 §7 identified large serving as unfinished. DF127/131/134 improved reconstruction and reuse,
DF130 changed new raw packs, and DF19 measured bulk reads after compaction. The pinned pipeline
still launches up to 16 goroutines per stream to compete for 2 worker slots on this host.
A later run can win before the run the client awaits. Even a winner verifies up to 1 MiB before output.
In raw/profile-a.txt the signed client and server together spend 53% of CPU in SHA-256 and 32% in
syscalls. Keep verification exact and move later checks off the path to the first byte.
The fixed 256 KiB alternative tripled allocations per executable GET (raw/controls.txt).
Dot MA2883 (9f878594, a different borrowed-run decoder) also shows why we count reads.
Duet F31 (63d48c39) found that a central governor could slow verification. Start with local scheduling.

## Measurement

From the root use Go 1.27.0 and set D=testing-harnesses/audits/astra-runtime.
Run `bash "$D/code/build.sh" /path/to/binary` with the same lab overlay on each engine.
For A use pin f668c492, for B see STATE. `bash "$D/code/screen.sh" A` varies serial reads.
`bash "$D/code/controls.sh" A` varies parallelism and read sizes. `bash "$D/code/compare.sh" A B`
rotates fresh processes. Feed its output to `python3 "$D/code/summary.py" FILE`.
A case is key / requested KiB (0 whole) / clients / requests. Latencies are microseconds.
Each response is signed at request time and checked for status, length, and every byte.
CPU, allocation and syscall deltas include both endpoints. RSS is process lifetime high water.
Pack bytes and ReadAt counts are native trace counters. Trace-off zeros are unmeasured.
Scrub bytes count completed passes including the last in progress. Reopen is cold for the store
but the OS page cache was warm. No physical disk or WAN latency claim. This is closed-loop.

## Research inputs

[Pai et al., Flash §§ on helpers and mapping](https://www.usenix.org/legacy/publications/library/proceedings/usenix99/full_papers/pai/pai_html/index.html)
separate I/O dispatch from data ownership. Keep the existing borrowed run buffers and pass task pointers.
Go 1.27 runtime/chan.go supplies FIFO dequeue. Completions still need explicit ordering.
[Performance Analysis and Tuning on Modern CPUs](https://github.com/dendibakh/perf-book/tree/c880e397229b990c2683947a4fb1306c8afcb3a2/chapters)
§§2.7, 8.3–4 and 13.4 motivated active profiling, footprint checks and testing scheduler assumptions.
Only the chapters directory was available upstream. No Atlas attachment was available.

## Candidate decisions

Apply 0001 then 0002 to the pin for C. From the root run `bash "$D/code/check-series.sh"`
on the research branch to compare the series with HEAD in a private index.
`bash "$D/code/prefix.sh" A B C` measures ordered workers and the synchronous local prefix.
On held-out vet, median first byte fell from 7.55 to 1.28 ms. Completion p99 rose from
77 to 93 ms and throughput fell from 428 to 400 MB/s. Trace-off pairs went the other way.
C adds one pack read. Keep experimental pending investigation of tails and saturation.
