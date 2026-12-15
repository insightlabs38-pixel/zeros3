# MA3387: DF103 to DF104/105 patch portability, not qualification

Regenerated six narrowly scoped candidates against both immutable
owners, removed only diff line-number headers, and hashed the exact
changed text. All six matched: archive MA3359, prune bundle MA3371,
CDC MA3375, directory roster MA3378, age-only MA3380, and server
bulk response MA3381. Changes elsewhere in the new owner still
need native interaction checks. Do not apply the stamped DF103
patches or carry their producer identity to DF104/105.

Reproduce with `python3 ma3387/portability.py` after the two owner
hydrators. The hash receipt distinguishes same text from successful
recompilation, good latency, or a qualified engine patch.
