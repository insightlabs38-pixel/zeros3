# MA2879 — Applied compact resident locator boundaries on natural runs

On 1,114,112 naturally persisted rows, unchanged run and pack bytes,
and the sealed dense fence, 8-bit anchored runtime bucket ends
lowered ZeroS3's reported resident locator-run metadata from
4,212,744 B to 3,411,978 B (19.0%). Both native run geometries
fit without widening. All 672 signed ranges and deep verification
matched; lookup and row verification consumed the same boundaries.

Median paired full-reopen CPU was 0.892× and wall 0.904×, with
five and six wins out of seven respectively. Initial allocated
bytes were 1.016× because both tables were built. Signed 4 KiB
serve wall was mixed (median 1.047×, three wins); no serving
speedup is claimed. [MA2882](../ma2882/PLAN.md) removes the wide
intermediate on the compact path. No on-disk layout changed.
