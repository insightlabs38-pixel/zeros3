# Actual process termination during grouped expiry
Separate on-disk v1/J2 controls cut before the second group
write, after the second write but before its sync, and after the
second confirmed sync but before store-cache application. Reopen
must preserve the earlier durable prefix, any permitted not-yet-
acknowledged complete records, and all outside-rule or boundary
sessions. Check the same count through signed list uploads and
retry to exact convergence. No process kill is a power-loss test;
report exactly the observed unconfirmed cut. Denial rollback and
cancellation are independent MA3528/MA3530 controls.
