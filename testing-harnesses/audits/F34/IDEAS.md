# F34 ideas beyond this audit's scope

Only work that F34's brief did not assign, or that needs a decision outside a research audit. Assigned directions
that were tried are reported in README.md with their verdicts, not here.

1. **Plan pricing of ZIP and gzip range reads.** With a ZIP seek index a 4 KiB read of a wheel costs ~10-25 ms
   instead of 6-9 s, but the planner still prices representations from its own model (F32: "a 380x mispricing").
   Re-pricing rep14 with the measured restart cost is plan-cache economics, which the F34 brief excludes.
2. **Format migration policy for type-4 ZIP segments.** A store written with the index cannot be read by older
   binaries. A production rollout needs a decision on reader-first release (ship the parser that accepts type 4 one
   release before any writer emits it) and on bundle/backup compatibility (F33 artifacts).
3. **Explicit archive headers on by default for npm-style tarballs.** XH cut prettier tgz 4 KiB reads to 0.28x for
   +0.3% bytes but did not help ruff sdist (0.86x). Choosing it per archive shape is an optimizer-objective question
   (it changes what the optimizer writes), outside reconstruction architecture.
4. **Memory governance for reconstruction state.** MEMO's state lives in the 96 MiB read cache; peak RSS still rose
   1.18-1.26x because decoded tokens are large and short-lived. F31 recommended against a central controller; a
   token-cache budget separate from the chunk cache is a resource-architecture follow-up.
