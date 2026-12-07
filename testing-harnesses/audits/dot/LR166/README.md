# LR166 complete: preserve independent digest progress in large ingest

**DESIGN_ONLY.** MA273's exact EOF proof eliminates a duplicated SHA on one real extent. MA275's fused large pipeline does not eliminate work: object SHA and ETag MD5 are different sequential states. Their separate lanes can overlap even when the overall process consumes similar CPU.

Measured each native stage on a single pinned CPU over existing Gear boundaries, using 8 MiB random, source-code repetition, and low-entropy inputs. Nine rotating repeats. Median per 512 KiB: CDC selection ~230–305 µs, object SHA ~302–318 µs, MD5 ~678–711 µs, chunk SHA sum ~305–308 µs. The latter is serial measurement of the per-chunk work; full pipeline may use two workers. No file or socket writes here.

A 162-cell finite event model uses ordered lanes, two chunk workers, a per-CPU task cap, bounded buffers, two eligible-task priorities, and a serial sink with independent elapsed delay. No-sink approximation with the same stage work gives fused/separate 1.000× at P=1, median 1.218× at P=2 and 1.444× at P=4. The signs agree with MA275 on the tested machine. Exact ratios do not predict the Go scheduler, cache bandwidth, GCs, or durable throughput. Model sink latencies are assumed, not calibrated device latencies.

Keep independent digest state for the large pipeline. For future work, stage-save a proven identical digest only under exact extent identity, or reduce boundary-scan dependency while locking the real output. Avoid assuming portable SIMD acceleration or changing CDC metadata by comparing only cycle speed. No new runtime default.
