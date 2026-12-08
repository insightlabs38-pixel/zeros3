# LR331: version-aware retention separates liveness from reuse

Frozen inputs from LR330. Align current source hashes with real version manifests; after the shadow expiration retain current roots only (70 curl, 12 nginx, 25 jq). 1,624 exact model root checks over four ownership layouts and two repeats. Mixed controls reuse the earlier 8-root/64 KiB choices. No real prune or allocation assumed.

| Cohort | Standalone current bytes | Mixed current bytes | Separate current/history current bytes | Mixed component charge after shadow |
|---|---:|---:|---:|---:|
| curl | 239,149 | 210,329 | 220,625 | 91,003 |
| nginx | 51,787 | 50,186 | 51,379 | 34,714 |
| jq | 107,700 | 111,696 | 107,790 | 47,710 |

In this experiment, constraining mixed dictionaries to exact chunks covered by a current root changes effectively nothing (curl 22 B of component charge, none in others); coverage alone doesn't solve the reuse/pinning bill. Separation releases most historical components (curl after-shadow shared 8,169 B, nginx 979 B, jq 98 B) but destroys much of the prior storage gain and does not win the current shadow in curl/nginx. Current-only jq loses to standalone even with mixed. This recommends pricing rewrite on prune, not making lifetime placement a universal default. [LR332](../LR332/PLAN.md) compares actual native pruned/repacked denominators next.
