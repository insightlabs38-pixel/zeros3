# LR479: decorate rank once before sorting staged manifests

Compare repeated rank lookup in a comparator against computing one rank per candidate and sorting compact rank/index integers. Both arms use LR478's existing mark-table ranks; history and non-manifest order remain stable. Four paired native rewrites at each scale, exact output pack IDs, deep verify and sampled visible objects.

| Case | Comparator → decorate whole-repack median | Allocation | Decorate faster |
|---|---:|---:|---:|
| 8,192 roots, full | 0.714→0.924 s | 148.91→148.08 MB | 2/4 |
| 16,384 roots, one source | 0.185→0.179 s | 62.52→62.52 MB | 3/4 |

The staged match is exact, but no convincing whole-rewrite benefit across both fixtures. Do not select this refactor on these data. It is held fixed in the next mark-population A/B to isolate that separate change.
