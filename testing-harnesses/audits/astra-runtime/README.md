# Astra | Native serving and resource execution

Branch `audit/astra-runtime`, [pin and current work](STATE.md). Production changes only in zeros3.go.
No format, signing, publication or durability changes. Owner-designated integrator runs final gates.

## Serving
DF125 §7 and DF19 motivated revisiting large GET after DF127/130/131/134.
The pin can launch 16 goroutines per stream competing for 2 worker slots here. Later runs can win
before the one the client needs. Profile A attributes 53% of CPU to SHA-256 and 32% to syscalls.
Keep verification exact. 0001 orders work and bounds dispatch. 0002 returns a verified local prefix
before starting speculative workers. Fixed 256 KiB runs tripled allocations per executable (controls.txt).
On held-out vet, C vs pin delivered the first byte in 1.28 vs 7.55 ms. Completion p99 rose from
77 to 93 ms and throughput fell from 428 to 400 MB/s. Trace-off pairs favored C on completion.
C adds a pack read. Keep experimental pending investigation of tails and saturation.
Dot MA2883 (9f878594) also motivates counting reads. Duet F31 (63d48c39) measured governor overhead.
[Pai et al., Flash](https://www.usenix.org/legacy/publications/library/proceedings/usenix99/full_papers/pai/pai_html/index.html)
separate I/O dispatch from data ownership. Keep borrowed buffers and pass task pointers.
Go 1.27 runtime/chan.go supplies FIFO dequeue. Completions still need explicit ordering.
[Perf book](https://github.com/dendibakh/perf-book/tree/c880e397229b990c2683947a4fb1306c8afcb3a2/chapters)
§§2.7, 8.3–4 and 13.4 informed profiling, footprint checks and scheduler controls. Atlas unavailable.

## Cache
0003 spends a slow long read on one speculative collection. [Ristretto tinyLFU.reset](https://github.com/dgraph-io/ristretto/blob/main/policy.go)
(blob ff6f2e37) ages history over many observations. Here one stale hint can trigger a 16 MiB copy
on each read. Renew on measured cost, restore after abandonment. A collision may lose a trial.
Even tags allow hits on shorter ranges. Verification, per-shard limits and global copy budget stand.

With one injected expensive-read marker per case, 8 MiB GET median heap bytes/op fell from
8,878,313 to 302,908. The held-out linker went from 7,917,400 to 229,254. No artificial waits.
Over 112 GETs the sampled direct allocation at longReader.next fell from 918 to 8 MiB.
Unprimed bulk controls allocated about 36 KB each, p99 rose from 52 to 67 ms. On a primed
three-client delta history, fewer hits raised allocation from 0.88 to 3.88 MB/GET and cut throughput
from 467 to 345 MB/s. Without priming, throughput reversed. D remains experimental.

## Reproduction and integration
From the root set D=testing-harnesses/audits/astra-runtime and TMPDIR to a private scratch directory.
Use Go 1.27.0 and the same lab overlay with `bash "$D/code/build.sh" /path/to/binary` per engine.
Run scripts in code/ with bash. screen.sh A and controls.sh A vary run geometry. compare.sh A B
and prefix.sh A B C rotate fresh processes. Run long.sh, long-auth.sh, long-profile.sh, long-control.sh
and long-history.sh with C D built with the overlay at 593df94ca. Use `python3 "$D/code/summary.py" FILE` for comparisons.
Each case is key / KiB (0 whole) / clients / requests. Times in microseconds unless labeled.
Signed loopback GETs check status, length and all bytes. Both endpoints count toward CPU, heap and
syscall deltas. RSS is lifetime high water. Pack bytes and ReadAt count come from native tracing.
Trace-off zeros are unmeasured. Scrub includes the last pass. Store reopened, OS page cache warm.
Closed-loop observations on a shared host. No WAN or physical device latency inference.

On this branch run `bash "$D/code/check-series.sh"` for exact parity in a private index.
Apply 0001–0004 to the pin via `gzip -dc "$p" | git apply --index` in order. 0004 adds two test costs.
For the cache unit alone use `bash "$D/code/long-only.sh" > "$TMPDIR/long.diff"`. This rebuilds
the source map for the pin and checks the standalone diff. Test receipts cover the combined engine.
