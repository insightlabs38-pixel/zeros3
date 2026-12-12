# MA1825: locator merge test on a real raw repack

Native DF79 repack of one 32,768-row source pack and a regular object with either 95% or 50% live. A real locator-level merge follows ordinary staging and keeps both old and new copies until safe source retirement. In its identical three rotated pairs, each rewrite exercised exactly one merge with 31,128 or 16,368 actual equal-length duplicate locator records. All 36 signed reopened ranges, copy counts, and output lengths matched.

| Case | Median whole allocated bytes | Replacement bytes |
|---|---:|---:|
| Mostly alive | 106.47→96.28 MB (−9.6%) | 4,358,000 both |
| Half alive | 57.21→51.53 MB (−9.9%) | 2,291,600 both |

Whole elapsed samples did not establish a consistent speedup; memory is the demonstrated benefit. MA1827 separately tests the clean large resident-level guard and native background/retired/duplicate cases. This is not a persisted locator format change.

Reproduce: apply this generator to disposable DF79, gofmt, add native test and run `go test -short -v -count=1 -run '^TestMA1825LocatorArenaNativeMerge$'` on ext4 via **GOTMPDIR**.
