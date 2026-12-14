# MA3098 · Older readers respect the compact grouped-journal fence

The two pinned historical readers accepted the ordinary explicit J2
control, then refused at the existing compact2 feature fence after
an actual compact write. Neither changed FORMAT.json or the journal.
The current shared reader returned the exact head and archived body.

The fixture pins pack V1 and disables unrelated storage features, so
the test isolates the journal fence rather than an older pack-format
refusal. It covers those two readers, not every prior release.
The experiment does not activate compact entries by default.
