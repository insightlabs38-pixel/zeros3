# MA291: mark a repeated context word once, not once per occurrence

**EFFECTIVE when verifying a repeated compression context.** A context word may appear at dozens of positions and be encountered repeatedly while proving the new pack's live coverage. Previously each occurrence materialized the same position list before the global bit mask discarded repeats. Now one worker claims each exact grouped word and marks all of its real positions once; colliding hashes still compare full bytes. A context with no repeated bucket retains the original flat scan. Dead-first screen, joined workers, final joint proof, and checked payload receipts are unchanged.

| 8 KiB context and matched local fixtures | Heap old → new | Wall new / A/A |
|---|---:|---:|
| Repeated structured input, pure proof | 137.75 → .47 MB | .018× / 1.033× |
| Mixed words, pure proof | 26.46 → 1.41 MB | .143× / .987× |
| Native 24 compressed records, keeps context | 100.37 → .67 MB | .031× / .938× |
| Native 24 compressed records, refuses context | 100.38 → .68 MB | .029× / .932× |

These are specific local context proofs, not whole repack speed. The accepted and rejected native fixtures verify decoded SHA and the exact set of payload receipts at the original boundary. Generated comparisons check per-window and per-byte proof state, completion and dead-screen polarity. For distinct windows, independent one-worker holdout ratios at 2, 8 and 64 KiB were 1.034, .995 and .932 versus stock A/A .993, 1.030 and .879; no sustained large change is supported. The first candidate mixed an extra branch into the distinct scan and is archived separately.

Bound the current optimization to repeated exact words; no false match may turn a refusal into acceptance. [Reproduction](REPRODUCE.md).
