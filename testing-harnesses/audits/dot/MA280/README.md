# MA280 complete: vectored segment output wins only in some large batches

**NEGATIVE_WITH_EVIDENCE for a default.** Compared actual ext4 contiguous offset writes against Linux vectored writes of individually owned headers and record payloads. Both produce the same complete bytes, cumulative SHA and record order at the correct offsets; per-call sync is a separate arm. Every batch is read back. Explicitly smaller vector submissions test progression across bounded lists, not an induced torn device write within one element.

| Confirmation, relative elapsed | Vector no sync | A/A no sync | Vector plus sync | A/A plus sync |
|---|---:|---:|---:|---:|
| 4 × 128 B | 1.387× | 1.038× | 1.053× | 1.043× |
| 64 × 128 B | 2.200× | 1.009× | .926× | .891× |
| 32 × 4 KiB | 1.102× | .930× | .998× | .987× |
| 64 × 64 KiB | .942× | .990× | .908× | .986× |

Larger scatter avoids a data copy but pays vector setup and must hash headers and payloads separately in order. Large synchronized writes in discovery did not repeat the confirmation gain; small batches show a real control-relative downside. This is a Linux bounded-file syscall lab, not an implementation of ZeroS3's full group-commit protocol, path to cross-platform support, nor a failure/power-loss test.

Keep the existing contiguous writer. If qualifying a conditional larger-batch path, measure real native publication throughput plus complete short-write, async abort, fallback, filesystem and architecture behavior. Do not add an unsafe IOV optimization for a small noisy point win.
