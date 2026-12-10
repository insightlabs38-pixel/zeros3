# MA1131: real signed root replacement reproduces the old FIFO defect

**EFFECTIVE for the eviction behavior, not a correctness/data-loss finding.** MA29 originally isolated stale FIFO keys in a synthetic cache. On pinned DF67/68, this follow-up uses genuine stored root files, atomically republishes a root under the same manifest (with a confirmed identity change), and issues exact signed reads over five full roots. Stock wrongly evicts the *new* incarnation when its old queue item reaches the front; the [old generation-aware patch](../MA29/patches/fifo-only.patch) retains the new incarnation and instead evicts the oldest live other root.

| Native test | New incarnation resident | Oldest other root resident | Charge at same cap |
|---|---|---|---:|
| Stock | no | yes | 111,912 B |
| Generation-aware | yes | no | 111,912 B |

Both arms returned eight exact signed 4 KiB ranges and passed deep Verify without fallback; the candidate repeated the same result under race. This test covers real file identity and cache plumbing, not the earlier synthetic churn benchmark or a speedup. [Forward functional diff](fifo-forward-functional.patch) is the exact tested source change and still needs producer-stamp regeneration for an integration artifact. Do not conflate the separate MA1130 root charge with FIFO correctness.
