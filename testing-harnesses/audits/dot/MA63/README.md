# MA63: Derived planner cache accounting and I/O

**Verdict: EFFECTIVE.** Tested DF39 `a87a40f288f58495b4ec8049522ff31cd2fb4d43`, zeros3.go 93,687–94,289. The core change combines bounded encoder reuse and retained entry accounting. A separate bounded reader candidate qualified on warm plans. No authority data format/default changes were made on this branch.

## Full native plans

Cumulative allocations per optimizer call, not peak RSS. Cold paired selections, analysis work and encode counts match; warm plans, hits and writes match. Initial fixture opening/copy excluded.

| Native lane | Stock → candidate MB | Paired time ratio (range) |
|---|---:|---:|
| df32, cold core | 511 → 367 | 0.94 (0.93–1.47) |
| text-wide, cold core | 6.78e+03 → 3.99e+03 | 0.89 (0.86–0.95) |
| ladder-wide, cold core | 8.98e+03 → 5.28e+03 | 1.04 (0.95–1.13) |
| df32, warm reader only | 14.7 → 8.37 | 0.93 (0.69–15.01) |
| text-wide, warm reader only | 220 → 92.1 | 0.77 (0.30–2.28) |

- **Budget correction:** in the 8 KiB same-pass and reopened replacement cases, stock denied the next entry; the patch accepts it without exceeding 8 KiB. A large-to-small replacement frees the old charge, and a failed directory creation no longer leaves a phantom 4 KiB. Reserve full temporary bytes against available disk; charge only final occupancy to the planner budget. In the real 1 MiB cap lane both engines stored 171 entries, skipped six and published the same 20 records; that lane did not reproduce the replacement-pressure win.
- **Encoder and reader:** on isolated 4 KiB writes, bounded writer reuse took 816 to 2.17 kB allocated with byte-identical persisted frames. Encoder spare buffers did not justify complicating the frame builder. The reader variant kept decoded data, size gating, checksums and authority results unchanged; it stays independently applicable, not silently bundled into the tested core. Warm allocation gains were clear; warm wall time was noisy.
- **Directory census:** skipping name sort alone was mostly neutral. Direct FileInfo batches at 8,192 files used 6.37 → 3.87 MB, with time ratio 0.70 (0.14–0.93). Native cache lifecycle passed. Keep as a separate candidate; no native throughput gain attributed to this alone.
- **Opt-in memo:** fresh CLI memo-hit speed did not reliably improve, unlike warm in-process key microbenchmarks. Memo creation had a lower paired median with shared executable hashing (16 objects: 0.62 (0.26–4.61); 640: 0.70 (0.35–1.10)); state hashes matched. Keep optional memo prototypes separate; version only the disposable key. No default-policy change.

## Qualification

Normal and tight-cache native comparisons preserved plans, all 20 applied records, whole/ranged bytes and deep verification after reopen. DF24 cache lifecycle and C2 memo invalidation passed. Byte-exact encoded entries, sorted inventory, pressure and failure controls, bounded reader/encoder race probes, core native race, vet, single-file builds and exact patch reconstruction completed. Decoder and directory prototypes do not widen any safety or authority boundary. No full root suite or real media failure was claimed.

[Method](METHOD.md) · [Reproduction](REPRODUCE.md) · [Core patch](patches/cache-core.patch) · [Reader patch](patches/reader.patch) · [Native receipts](raw/native-receipts.txt)
