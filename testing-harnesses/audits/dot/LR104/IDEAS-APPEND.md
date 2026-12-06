- Existing replay interns only the most recent entire page recipe. Compare
  bounded small exact witness sets against repeated rotations, without
  extending trusted state beyond the current replay.
- Model a gated dictionary only as a disposable candidate until larger
  histories show storage benefit after accounting for checksums, headers,
  rewrite cost and read failure behavior.
- Measure real page-file allocation, not just encoded recipe bytes. The
  pages include allocated root and leaf files even when logical data are tiny.
