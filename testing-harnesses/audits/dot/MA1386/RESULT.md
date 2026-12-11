# MA1386: cumulative LIST compatibility bundle

Standalone alternative to separately applying MA1375, MA1381 and MA1383. Exact parent source: DF71/DF72 `7f46a23d99a45afe261c205eeb7067023cfeaf32`. Contains conditional descriptor grouping/verified manifest scratch, bounded response scratch, and the optional owned-cursor cleanup. No writer, raw retention, encoded-sizing, layout or authority policy changes.

- 17 focused groups passed normally and under the race detector. Includes compact/legacy/large manifest fixtures, signed LISTs during actual locator replacement and pack retirement, concurrent response reuse/continuations, the two authentic archive path sets, S3 escaping and standard pagination.
- Both Linux architectures built. Producer keys unchanged; zero-fuzz patch reconstruction yields SHA-256 `0334bdf7815938d1c562b133832e03bfa3a175aa581c60feb3e7ec661e2d469f`. The finite suite was targeted, not a claim of a full root-suite run.
- This batch qualifies the interactions and patch stack, not additive percentage savings. The optional cursor cleanup had little performance effect on ordinary release paths; prefer only the individual patch you want when not applying the full bundle.

Use `patch --batch --fuzz=0 -p1` in a disposable exact-base worktree. Copy the supplied test files to the module root; `MA1383_RELEASES` points to the folder with the two pinned archives specified in `run.sh`. Run the supplied focused test selection and `-race` using Go 1.27.0. No need to regenerate this patch from older experimental sources.
