# LR102 qualification

The discovery panel did 96 real completions. The independent held panel
did 64, and the process-start loose control added 16. Final chunk refs,
object SHA and multipart ETag matched their baseline in each panel;
the held panel streamed back committed bytes for each arm. The shaped
matrix added 16 exact completions. A missing local part chunk returned
the same first error and preceding bytes through all four read arms,
including under race. All three preview patches reapplied exactly.
No signed timing, remote medium, or full-suite claim.
