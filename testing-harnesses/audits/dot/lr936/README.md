# LR936: where the ordered replay buffer is actually avoidable

[Bounded-Memory Parallel Image Pulling (July 2026), §§ IV–VI](https://arxiv.org/html/2607.05596v1)
replaces ordered in-memory reassembly with offset writes to a local seekable
file. It trades a compressed-digest readback for a bounded heap and overlaps
that read with verified unpacking. It still reports a serial inflation limit
inside a monolithic layer and identifies sparse access and slow local
storage as limits. Its measured daemon memory is not a transferable estimate
for a signed ZIP range: an HTTP writer cannot fill an arbitrary offset, and
disk spill would create new work and latency for sparse reads.

The narrower transfer is to remove order-only ownership from bytes already
present in the checked ZIP table, not to spool the response. `node model.js`
prices five deterministic synthetic rosters in the current 16 MiB plaintext
and 256-entry batching shape. Compare copied raw spans, immutable raw
aliases with the same jobs, aliases without raw jobs, and optional 8/2 MiB
owned-output limits. Checks cover 125 index/length/signature stream prefixes,
including a refused write; these are structural checks, not ZIP-byte or
integrity tests. Modeled job times are arbitrary ticks, never Go timing.

- Metadata case: peak owned output 1,960,960 to 393,216 B; raw bypass
  jobs 257 to 128. Archive table and worker-local memory are excluded.
- Wide raw case: 11,034,624 to 147,456 B. This tests the absence of a raw
  output charge, not whether published ZIPs contain such a table.
- A 19 MiB STORED singleton is unchanged. A cap allowing oversize singleton
  progress is not a hard memory bound. This motivates testing bounded
  scratch separately, not quietly dropping giant-entry buffering.
- A heavy first reconstruction retains 8 MiB even with a tight cap, and
  the cap adds a barrier. Do not add a new default cap or disk spill based
  on the model. The serial control does not schedule goroutines.

MA3718 tests the direct raw bypass on actual checked ZIP tables without
changing read-ahead, verification, or output order. Output staging and
true in-order backpressure can be evaluated separately if the native
receipt shows a material residual cost.

[Prism's measurement protocol](https://github.com/facebookresearch/prism/blob/main/docs/timing-protocol.md)
separately verifies file residency before classifying a phase cold.
[FAST '26 buffered I/O study](https://www.usenix.org/conference/fast26/presentation/zhan)
distinguishes buffered partial writes from read reuse; it does not justify
changing existing ZeroS3 I/O policy. For the MA3704 limitation, measure
residency before timing on the engine's live descriptor, then keep logical
checked reads and device counters separate (MA3716).
