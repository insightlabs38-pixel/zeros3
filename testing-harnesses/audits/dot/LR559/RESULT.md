# LR559 | Share a maintenance observation, not a stale cache

DINGO ([Athlur et al., OSDI 2026](https://www.usenix.org/system/files/osdi26-athlur.pdf), §§4–6) declares overlapping maintenance reads and deadlines rather than relying on the normal cache. [ACOS](https://www.usenix.org/system/files/fast26-baron-updated.pdf), §3.3, describes immutable container compaction and integrity checks as separate maintenance responsibilities. [DisCoGC](https://www.usenix.org/system/files/fast26-bian.pdf), §§3–5, instead mixes discard with selective compaction. These papers do not imply device-level savings in ZeroS3. This experiment takes the narrow analogue of DINGO: share verification work only while two read-only reports observe the same sealed store state.

Test-only adapter over [MA1697](../MA1697/) with MA1707-equivalent binary tier status: (0) independent scans and usages; (1) share root scan only; (2) share root scan and pack usage. The latter two still run every report-specific walk and check. 4,096 objects and retained historical roots per store, six kinds of state/arm across loose and packed; seven alternating rounds for each. All 42 pairs of full GC/tier reports and signed survivor bodies were exact.

| Layout/metric | Independent | Shared root scan | Both shared |
|---|---:|---:|---:|
| Loose, allocated MB | 38.75 | 25.10 | 25.09 |
| Loose, CPU ms | 146.0 | 99.9 | 89.1 |
| Packed, allocated MB | 13.91 | 6.96 | 6.96 |
| Packed, CPU ms | 28.0 | 14.7 | 13.4 |

The shared mark accounts for almost all allocation savings; pack-accounting reuse is secondary. The numbers cover complete in-process report pairs on healthy sealed stores, excluding open/CLI, not device I/O. Never use this to carry a verdict across mutation, reopen, snapshot changes, destructive GC, remote verification, or a different verification depth. Next: use release bytes and mixed root categories; test sharing the duplicate loose walk only under the same observation.
