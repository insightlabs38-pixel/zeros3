# MA63 reproduction

Use scratch Linux amd64, Go 1.27.0, Python 3, and a checkout containing DF39 a87a40f288f58495b4ec8049522ff31cd2fb4d43. The pinned production source and root test files are read from Git. All patch variants apply to that exact source. Creating the synthetic cache files, executable copies, and 640-object CLI stores does not modify a user store.

```bash
bash code/reproduce.sh controls "$REPO"
bash code/reproduce.sh benchmark "$REPO"
bash code/reproduce.sh native "$REPO"
bash code/reproduce.sh cli "$REPO"
bash code/reproduce.sh qualification "$REPO"
# Use LR37's published generators for the text-wide and ladder-wide stores.
MA63_FIXTURES=/path/to/LR37/tmp/native-fixtures bash code/reproduce.sh native "$REPO"
```

The cache-core diff combines writer and retained occupancy accounting; reader, direct scan, and opt-in memo diffs are independent. The memo variants intentionally invalidate the derived no-change keys on upgrade. Scope tests exercise actual same-size journal changes, cache file output and ordering. The parallel probe borrows pooled objects from independent caches, never from the same mutable cache accounting instance. CPU affinity uses 2 and 5 for most pairings; reader isolation uses 6 and 7; cold CLI uses 3 and 4. Adjust if unavailable but keep one CPU for each entire pair and reverse order as provided. No outcome depends on reproducing a particular elapsed time or executable file offset.
