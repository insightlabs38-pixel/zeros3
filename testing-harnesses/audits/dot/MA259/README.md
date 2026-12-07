# MA259 complete: plan-cache miss cleanup has two costs

**Lab tradeoff, no selected behavior change.** A disposable cache reader can observe an incomplete old file, then run unconditional name cleanup after another writer has published a valid replacement. A cache-instance interleaving harness exercises that timing; both modes record the incomplete old body as a miss. Leaving it alone preserves the replacement, while the original cleanup discards it.

Keeping every failed file is not a robust default. On a one-block ext4 budget, an old bad same-rank entry that is left alone prevents admission of a fresh valid plan. The original cleanup frees the block and admits it. These are local controlled cache instances, not a claim that supported deployment orchestration allows the same timing or that any incorrect plan was accepted.

Preserve the current overlay. Only revisit with measurable native producer/trim concurrency and a cleanup policy that protects newer publications without letting incomplete entries monopolize the cache. No format or wire change.
