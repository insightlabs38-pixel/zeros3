First launch passed the other extractor’s --probe flag. It exited before generating or running any tests. The corrected launcher explicitly selects --mode probe; no qualified phase was repeated.

The corrected launch passed all 252 ordinary cases. The race command
then exited with zero diagnostic bytes at a full receipt filesystem.
That does not establish whether race tests executed or a test failure.
Reuse the checked ordinary receipt and route missing lanes' diagnostics
through scratch. Recovered only dedicated build cache and closed,
byte-verified artifacts under all serial locks. No coverage or floor
change.
