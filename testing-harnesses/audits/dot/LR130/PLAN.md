# LR130: Price per-level false positives at an equal budget
Inspired by Monkey and recent adaptive Bloom allocation work, compare
the existing uniform split-block allocation with front-loaded and
largest-level-protecting policies at identical allocated block bytes.
Separate total false positives from real interleaved native lookup
time and account for exact table locality. Vary absent, recent, cold
and duplicate-heavy queries; keep full SHA comparison and confirm
every expected result. Check ordinary geometry stability after small
merges before proposing integration.
