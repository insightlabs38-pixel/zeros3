# LR900: Exact Gear-state skipping pays only for the right input

[Research and algebra](PLAN.md). Modulo 2⁶⁴ the frozen Gear hash
reaches a fixed low-16-bit state on equal-byte runs. The scanner
checks the first 16 bytes exactly, validates each candidate word
and computes the skipped full 64-bit state algebraically. No
boundary change, different chunk count or storage-space claim.

Ordinary and race each passed 1,781,760 exact cut-offset/full-state
cases, plus byte-identical boundary digests across eight workloads
and four read widths. Authentic controls were the first 4 MiB of
curl's original tar and of the Go executable. The SQLite file is a
real SQLite layout with intentionally zero-heavy blob contents.

| 4 MiB corpus | Stock / prefix / periodic 1 KiB / stock (ms, medians) |
|---|---:|
| All zeros | 1.781 / 0.196 / 0.240 / 1.711 |
| Random | 1.393 / 1.397 / 1.420 / 1.387 |
| Shifted mixed runs | 1.508 / 1.335 / 0.875 / 1.518 |
| Zero-heavy SQLite | 1.697 / 1.694 / 0.836 / 1.630 |
| Original curl tar | 1.481 / 1.469 / 1.534 / 1.504 |
| Go executable | 1.423 / 1.414 / 1.508 / 1.485 |

Periodic scanning roughly halves the SQLite fixture and reduces
mixed scan time, but does not justify an unconditional path.
Prefix gating wins on continuous padding, not general archives.
No whole-ingest or platform timing is implied. LR901 tests whether
a cheaply bounded gate distinguishes those workloads before a
production change is considered.

[Ordinary](receipts/focus.log) · [Race](receipts/race.log) ·
[Four-round timing](receipts/bench.log) · [Medians](receipts/medians.tsv).
Absolute local paths are removed from archived logs. Reproduce
with `bash lr900/run.sh`; [fixture hashes](raw/fixtures.txt).
