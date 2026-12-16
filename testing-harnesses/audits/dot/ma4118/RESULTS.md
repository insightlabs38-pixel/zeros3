# MA4118: shallow preference with fallback reverses after the next version

Four actual row-aligned checkpoints per family, all over 1 MiB, same
bytes across four explicit-prefer lanes. The first two retire before
the fourth upload; the third retires after it. In the fresh control
only the last version is ingested. All 12 ext4/count/source rows and
exact signed byte witnesses matched ordinary and race.

| Family | Before fourth PUT: deepest / shallow / hard | Latest-only after other roots retire: deepest / shallow / hard / fresh |
|---|---:|---:|
| OLMo F32 | 5,771,264 / 4,554,752 / 4,554,752 | 3,170,304 / 5,787,648 / 3,170,304 / 3,170,304 B |
| Pythia F32 | 4,579,328 / 3,948,544 / 3,948,544 | 3,170,304 / 4,595,712 / 3,170,304 / 3,170,304 B |
| Smol BF16 | 5,492,736 / 4,325,376 / 4,325,376 | 3,170,304 / 5,500,928 / 3,170,304 / 3,170,304 B |

Shallow preference with deeper fallback initially saves 14–21%, then
costs 45–83% more ext4 space for the newest version and reads 2.73–3.39×
the representation-source bytes across six sparse scopes. Stock's
previous body reached depth three, then the latest document was
independent (depth one); the shallow candidate stayed at depth two
until rollover and could inherit that previous chain (depth three).
The hard one-hop lane retained the earlier improvement and matched
fresh standalone final storage; it did not beat the stock standalone
endpoint. Fresh baseline does not establish migration cost.

This rules out the simple shallow-with-fallback promotion on this
lifecycle. It is not today's unforced optimizer, a complete-checkpoint
claim, physical-device traffic or a p95 claim. [MA4148](../ma4148/PLAN.md)
separates pruning before versus after rollover and tests one narrow
selectable-basis guard against the hard cap and original policies.
