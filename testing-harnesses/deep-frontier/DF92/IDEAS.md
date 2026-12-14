# DF92 ideas

| id | idea | why beyond DF92 | evidence |
|---|---|---|---|
| D92-I1 | Pack live loose chunks (authority record pieces, unknown-size uploads) during scheduled maintenance | A layout and pack-selection change (out of DF92's scope, which excludes pack selection). Loose pieces are never packed: each costs a 4 KiB block, a shard directory and a stat in every scheduled mark (the DF49 detection schedule). | auth 20k: 20,064 pieces of 134 B = 148 MB allocated for 2.6 MB; at 100k the per-pass stats are 57% of a quiet pass's CPU (raw/ab-auth100k, profile in README). |
