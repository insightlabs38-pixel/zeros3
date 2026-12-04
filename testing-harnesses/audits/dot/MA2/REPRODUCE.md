# Reproduce MA2

Use Go 1.27.0 and three detached worktrees at `133703d6d8a8d7c6c6eccf4218b88877ae15ab36`. Copy `code/ma2_probe_test.go` and `code/ma2_reference_test.go` into each source root. Leave control untouched, apply `patches/ma2-peek.patch` to ablate, or apply `patches/ma2-slab.patch` to candidate (alternatives, never stack). Run `git apply --check` first. Do not add the test files or apply patches to the audit branch root.

In each checkout, `GOMAXPROCS=4 go test -c -o "$OUT/ma2-$variant-final.test" .`, where variant is control, ablate or candidate. Then outside all build activity:

```bash
bash code/ab.sh "$OUT" > "$OUT/ab.txt"
python3 code/summarize.py "$OUT/ab.txt"
```

Copy `code/ma2_fuzz_test.go` into candidate for the differential fuzz lane. See `raw/qualification.txt` for exact focused test selection and commands. The fuzz edits are bounded, deterministic seeds exercise scanner callback, checksum and short-read cases, and the original and candidate are compared in the same process. Source map regeneration and live-tip reevaluation remain integration tasks; only the standalone source patch is proposed, without line-map churn.
