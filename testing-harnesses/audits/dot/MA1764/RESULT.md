# MA1764: grouped status releases handles on the fast path and on fallback

Use the MA1762 engine (exact native blob in raw/input.log). Two healthy grouped fixtures, each with 640 native records. Eight concurrent readers made 160 exact status calls per fixture. Linux handle counts were restricted to the scratch authority group files.

| Case | Open group handles before | After | Fast path |
|---|---:|---:|---|
| Within capture budget | 8 | 8 | Yes |
| 109 groups, over the 32-handle cap | 109 | 109 | No |

No pinned descriptors persisted at the observed endpoints; this does not measure instantaneous total handles across concurrent requests. Both paths returned correct complete status. Add the adjacent Linux test to the MA1762 engine; `go test -short -v -count=1 -run '^TestMA1764GroupedStatusReleasesPinnedHandles$'`.
