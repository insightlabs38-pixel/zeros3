# Reproduce MA257

Create both native seed stores via MA256's stock executable. Keep the original seeds. Clone each twice; mark only the experimental clone with an empty .MA257_DISPOSABLE file. Run `python3 code/rewrite.py "$experimental_clone"` and save stdout as dev-wire.log or holdout-wire.log. On both clones rerun the *same* MA256 stock executable and save the baseline/rewritten logs. The checker compares exact graph SHA and option counters. Verify split archive checksums.

The script refuses unmarked roots, malformed frames, unexpected wire keys, and unverifiable decompressed payloads. It uses standard Python only and is not production maintenance.
