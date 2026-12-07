# LR251: class dictionaries do not beat native archive storage

**Completed; do not port this as a general storage codec.** Measured the fixed class-only policy and native archive planner against the same four complete uncompressed tar byte streams. All 4,096 custom cold-range checks passed. In the native sandbox all four planner runs chose ordinary CDC and the apply pass made zero changes; reopened whole/selected ranges stayed exact and deep verification passed.

| Exact tar subject | Fixed class-policy bytes | Best native planner closure bytes | Candidate excess |
|---|---:|---:|---:|
| curl | 7,709,823 | 4,881,065 | 58.0% |
| nginx | 2,188,226 | 1,393,611 | 57.0% |
| Lua | 498,965 | 403,056 | 23.8% |
| zlib | 1,804,269 | 1,655,781 | 9.0% |

The model's dictionary savings over independently compressed 4 KiB frames remain real (curl 6.0% on the whole file). They do not survive a comparison with the existing storage-oriented native baseline, even before pricing a real candidate pack integration. The native numbers are optimizer closure estimates, not occupied disk blocks. This comparison also does **not** match cold I/O constraints: the 4 KiB-frame lane pays a hard cold byte cap, while the archive optimizer favors storage. To follow that narrower direction, measure actual native read amplification on the same files rather than comparing its modeled decoded work/time with the candidate's charged compressed p95.

Native source: closed DF49 plus selected overlay through MA474 (SHA-256 0b883fbdf38b60e9d0c49a673e9d303e61026d74556301138a97e7655cb75ab6). Reproduce with PLAN.md, raw/whole-dict.jsonl and raw/native.log.
