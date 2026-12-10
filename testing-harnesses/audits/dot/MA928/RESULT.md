# MA928: use owned one-member Git table bytes without a duplicate copy
Pristine DF64, four native table shapes, 16 exact whole replay controls; isolated metadata timings only. Each trial reopened original table bytes and verified every decoded row and metadata hash. Capped multi-member capacity reserve independently tested. Source owns the bytes returned by getExact / repReadObject; no weakening of digest checks or stored-role/size constraints.

- One member, real-derived 1,024-piece Git OFS: allocation ratio .667, CPU .362, all seven pairs lower. The tiny 13-entry table also saved allocation (.704), but CPU timing .933 was less decisive.
- Multi-member reserve, libarchive REF and the 8,221-entry generated table: .824/.804 allocated and .908/.861 CPU. Single-member arm is inert on multi; reserve is inert on single.
- Keep the two options independent. These ratios isolate table work, not signed whole latency. Test above the exact Git replay patch and with packed signed controls before advocating defaults. No change to the common table assembler in this experiment.
