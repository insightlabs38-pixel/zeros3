# MA1897: A frozen representation roster changes the late-publication boundary

Pinned DF79. After the final proof's roster selection and before root
opens, the test calls the ordinary builder to publish a representation
for an already-live manifest in a private store. All six runs retained
exact signed response bytes. The scope is which optional roots the
report sees during concurrent publication, not object correctness.

| Prior root files | Ordinary Verify | Bounded roster | Roster with a test-only directory-change check |
|---|---:|---:|---:|
| No prior roots | 1 verified | 0 verified | 1 verified |
| One prior root | 2 verified | 1 verified | 2 verified |

The unguarded MA1893 candidate is not behavior-preserving across this
standard transition. Checking the directory seen before and after roster
collection repaired these two cases by falling back, but timestamps
are not a durable generation and do not close all interleavings.
No inventory patch selected. Retain native exact artifact plus the
static performance evidence separately.
