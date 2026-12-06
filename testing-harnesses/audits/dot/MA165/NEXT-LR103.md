# LR103 next: loose chunk read scratch vs lifetime and file I/O cost

Read recent small-I/O and buffer management work. Use native fallback
completion over verified loose refs. Compare os.ReadFile with bounded
per-reader owned scratch, exact EOF and continuation behavior, optional
reuse of packed stored scratch where non-overlapping, and warm/pressure
controls. Keep immutable source digests and existing error/fallback paths.
Do not broadly change CAS or introduce a global pool from microbenchmarks.
