# LR674: upper-bound journal predecessor references
Pinned DF80/81 compact journal. [XLL at NSDI '26](https://www.usenix.org/system/files/nsdi26-shawger.pdf)
uses shared log references with strict durable liveness; this is a
different, local accounting question. Could an overwrite or delete
archive the previous root using metadata already visible in replay state?
No native encoder, format fence or authority rule is changed here.

Exercise real changing small source members from four public releases per
family: actual puts, over-writes, delete/recreate and exact native reopen.
The compact frame parser gives the written predecessor and current root.
All 273 prior roots matched the reconstructed manifest ID, digest, size,
ETag and content type when replay starts at the beginning. Keep the fresh
archive version UUID, archive time, and a full SHA-256 guard; the
conservative variant additionally keeps the previous manifest UUID.

| Family | Actual log bytes | Conservative ceiling | Digest-only ceiling |
|---|---:|---:|---:|
| curl | 40,456 | 3,360 (8.3%) | 6,048 (14.9%) |
| nginx | 14,500 | 1,200 (8.3%) | 2,160 (14.9%) |
| zstd | 10,914 | 900 (8.2%) | 1,620 (14.8%) |

Synthetic resets every 32 ops without a checkpoint-provided map forced
221 of 273 records to retain full predecessors. This is a cold fallback
stress test, not a claim about current checkpoint behavior. The guarded
ceiling missed the 10% screen even with perfect provenance, before
recovery-format complexity. Don't change compact2. The curl arm's
completed observations were retained; nginx needed a wider member-size
cap to obtain a useful panel and was run alongside zstd.
