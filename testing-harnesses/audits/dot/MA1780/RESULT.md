# MA1780: full loose-CAS publication with a warm guard and cold-key ablation

Same DF79 engine as MA1779. 512 deterministic distinct 8 KiB chunks per case, written through native stage, flush, publication claims, rename and file/directory fsync. Reopen and verify all 512 exact bytes in each of 48 arms. The guarded candidate changes only the shard-readiness precheck; the combined candidate also changes cold key/path allocation. Four rotated repeats each for 1/4 writers and cold/pre-created sharp controls.

- Warm allocation: ~4.2% fewer bytes for the guard alone (2,090 fewer allocations in the median 1-writer/4-writer runs). Combined prototype adds little in warm controls.
- Cold allocation: ~1.4–3.8% fewer bytes for the guard in paired scenarios because a second shard check occurs after setup. Combined prototype reduced cold allocations by ~5–7% in bytes and ~16% by count.
- Paired full publish wall timing was noisy on this host, without a consistent full-publish speedup across lanes. Internal helper CPU savings do not establish end-to-end latency.
- Keep the warm guard as the small independent qualification target; retain reproducible cold prototype, not a selected production patch. It needs a separate review of first-use behavior and less noisy measurement.

Reproduce on disposable pinned source: copy MA1779 `generate.py` and run it, then run this directory's `python3 generate.py zeros3.go --probe`; gofmt; add `ma1780_test.go` and run `go test -short -v -count=1 -run '^TestMA1780NativeDurablePublish$'` with **GOTMPDIR** on ext4.
