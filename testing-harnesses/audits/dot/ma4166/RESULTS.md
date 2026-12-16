# MA4166: a single rewrite after model-base retirement buys back real space

Re-opened actual OLMo, Pythia and Smol histories use the strict one-hop
policy, publish newest first, and delete/prune all previous visible roots.
Rebuild only the newest optional representation against no prior basis,
prove it, publish at the same manifest UUID, collect/repack/reopen. No
authoritative namespace rewrite. Signed whole and six scattered 4KiB
ranges remain identical in the rewrite and same-maintenance controls.

| Family | Retained ext4 B no rewrite → flat | Scattered codec-source B no rewrite → flat |
|---|---:|---:|
| OLMo | 4,554,752 → 3,170,304 (−30.4%) | 3,778,449 → 1,779,939 |
| Pythia | 3,948,544 → 3,170,304 (−19.7%) | 3,705,640 → 1,807,401 |
| Smol | 4,329,472 → 3,170,304 (−26.8%) | 2,699,219 → 1,365,563 |

Publishing adds 1,576,960 B temporary ext4 allocation per fixture before
the second collection; maximum observed post-retirement holdings are
5.53–6.13 MB. That's a snapshot at the publication boundary, not peak
during the rewrite, device bytes or power-loss proof. Paid work and
transient space are larger than net space reclaimed once. The codec-source
counter tracks encoded bytes, not latency. The [live sibling control](../ma4192/PLAN.md)
tests the crucial case where all underlying bases are not exclusive.
Keep off default and do not infer cross-key ownership from this fixture.

All six measurements and three family witnesses agree ordinary/race.
