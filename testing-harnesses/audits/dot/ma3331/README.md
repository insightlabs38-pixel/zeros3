# MA3331: scoped sparse purge witness, DF99/100 qualified

Standalone DF99/100 engine `c1989e044be36684fc73aca2ee3405afee9130da`.
Instead of indexing every retained digest for a sparse removal
frame, test only candidates. A lone candidate needs no witness
map. Dense removals preserve the incumbent path. Aliases to
current or retained versions remain protected; ordering,
multiplicity and the all-zero unknown-root behavior are preserved.

Eight ordinary/race groups matched 30 retirement cases and a
real 160-version narrow prune with exact retained history and
current object after reopen. Exact forward/reverse and Linux
amd64/arm64 passed. The MA3326 memory savings were an isolated
witness measurement, not a whole-command result.

[MA3358](../ma3358/PLAN.md) combines its source transform on
DF103 only after confirming the planner's exact declaration.
