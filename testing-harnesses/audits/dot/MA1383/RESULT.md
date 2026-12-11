# MA1383: standalone LIST cursor ownership and real release paths

Small independent DF71/DF72 patch (`7f46a23d99a45afe261c205eeb7067023cfeaf32`) to share owned result keys with the cursor and delimiter seek. It does not change the eight-fold seek threshold or require MA1375/MA1381.

- Held-out path sets came from 4,029 curl 8.14.1 and 500 nginx 1.28.0 regular archive entries (names unmodified, payload fixture held constant). After reopen, overlay deletes and Unicode additions, 161 full namespace pages matched the stock function and all three signed delimiter pages matched keys, prefixes, truncation and cursor. Both stores passed deep verification. Some prefix lanes had no matches by design. Across the raw archive trees, the groups large enough to seek had median prefixes of only 11 B (curl) and 9 B (nginx), consistent with the smaller gains than in the long-prefix stress lane.
- Direct scan on ordinary release paths showed little change in allocation (at most 144 B saved per measured page) and mixed timing. Keep MA1378's synthetic dense-long-prefix improvement scoped to that shape; this qualified option has no broad throughput claim.
- 13 focused groups passed normally and under the race detector. Both Linux builds passed. Producer keys unchanged; zero-fuzz replay matched SHA-256 `1570cd44e39a634aa6498276478ddc2f65caebb1c69da417101bb3821f7dd205`.

Apply the supplied patch in a disposable exact-base worktree. Copy both test files into the module root. Set `MA1383_RELEASES` to a directory of the two archives pinned in `run.sh`; the signed holdout deliberately refuses to count missing fixtures as evidence. The generator isn't needed to apply the patch.
