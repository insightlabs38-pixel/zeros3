# MA2523: shorten the stream-flight registry critical section

The stock negotiate path checks a bounded active-flight registry. Start
stores an immutable record list and caps concurrent active lists at 32.
Compare stock A/A with a fixed 32-entry snapshot taken under the same
registry lock, doing descriptor intersection after releasing it. Test a
separate branch for four-or-fewer lookups without a map. This is only a
lock/membership method benchmark, not a server speed claim. Run exact
idle/active/retired membership, parallel start/finish, and focused race
checks. The snapshot approach still requires native signed overlap
qualification before any engine patch is selected.

Result: exact active, retired and disjoint behavior and parallel
start/finish passed, including the focused race check. In the four-flight
pressure control the snapshot yielded 11.3 µs vs 19.1–19.4 µs; deep was
82–87 vs 140 µs. Idle regressed by 14–20 ns. Tiny linear selection was
best on the single-query lane (132 vs 357–359 ns). Try a native helper
which keeps the zero-flight return before building the snapshot; these
results do not demonstrate server-level throughput or latency.
