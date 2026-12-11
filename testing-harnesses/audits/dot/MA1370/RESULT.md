# MA1370: qualified combined LIST fast paths

- Base: DF71/DF72 `7f46a23d99a45afe261c205eeb7067023cfeaf32`. The patch is standalone against that commit; do not stack it on MA1360 or MA1366.
- On a large page under a configured 4–32 descriptor cap, group manifest reads only if two sample windows predict descriptor churn. Otherwise, use the page-local 4 KiB scratch buffer only when at least six of eight sampled manifest locations are eligible hot raw records. Neither choice changes LIST order, reply format, or the fallback.
- MA1368's signed four-mode comparison found distinct wins, not additive ones: scratch lowered allocation from 1.20 MB to 0.88 MB on the default-cap scattered case; grouping cut file opens from 1,000 to 40 on the cap-16 case. This batch qualifies the combined wiring, not an additional speedup.
- 12 focused groups passed normally and under the race detector. The concurrent test checked 42 signed LIST responses against exact XML while replacing locators and retiring eight packs per arm. Raw, compressed, loose, small-page and legacy ZMF2 controls passed.
- Linux amd64 and arm64 built with Go 1.27.0. Producer keys did not change; zero-fuzz reapplication reproduced the tested source SHA-256 `9aaba88cd5a7aba7652380614bb790a9bd4ca98e2b582080aae3dd747e891d4e`.
- No writer, raw-retention, or compression-policy changes. Apply the patch in a disposable worktree at the pinned commit and copy both supplied test files to its root; the selection in `run.sh` identifies the focused tests. The generation script documents ancestry, not a prerequisite for applying the patch.
