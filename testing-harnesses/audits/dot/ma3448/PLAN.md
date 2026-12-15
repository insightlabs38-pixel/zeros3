# MA3448: price exact buffer reservation for a real lost journal
After validating that all redo units are contiguous, the incumbent
grows a byte slice repeatedly to materialize the restored suffix.
For a sufficiently long checked interval, reserve its exact logical
length but retain the same single write, quarantine, truncation and
sync. Price complete owner reopen after losing a contiguous suffix,
not intact preflight or large old-tail quarantine. Verify original
journal bytes, all restored names, exact signed samples and small/
large cases in ordinary and race lanes. No default from isolated
growth arguments.
