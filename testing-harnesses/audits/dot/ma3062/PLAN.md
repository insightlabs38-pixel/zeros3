# MA3062 · Re-run DF94’s official fast native test lane with only MA3055

The existing fast suite failed the unbounded concurrent-inventory
fixture. Verify the entire DF94 root Go source/test roster and exact
fixture blobs against GitHub, then apply only MA3055's test-file patch.
Rebuild the pinned official t1run and use the same normal costs file
and fast threshold. Use an isolated, reusable cache; limit disk, per-test
wall time and overall time, and scrub ambient credentials. No format,
production code, branch, deployment or remote-service action. This runs
the official fast *test lane*, not the validator's preceding formatting,
vet and source map steps. Compare the roster and report every failure.

Recover runner-inputs.git-blobs from immutable DF94 commit
2cb714ae5c9124f409be5d433bbe2ff805f057f5 into the stage's upstream
directory if not already staged. They are unchanged upstream blobs,
not duplicated on the audit branch. The fixture tool restores only
listed files from the exact existing historical source archive and
refuses a mismatched blob.
