# MA1192: try to falsify conservative prefetch admission

Use official Pingora and zlib release archives, 2 and 3 MiB persistent
budgets, and otherwise unchanged baseline/candidate from MA1189.
Prewarm small zlib pages, issue one larger Pingora scan, restart,
then return either to the known peer or directly to narrow prefix/tail
reads of the same large archive. Repeat after a second restart and
charge whole trace bytes plus settled local allocated space.
A guard helping the old peer only by slowing genuine revisits is
not a blanket default. Isolate same-object reversal, not a rerun of
curl/nginx alone. No format or verification change.
