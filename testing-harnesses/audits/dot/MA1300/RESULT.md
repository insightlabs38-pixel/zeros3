# MA1300: history wire variants and a checkpoint-backed CLI restore

Same qualified MA1299 engine SHA-256
`d5aa59674447faf363b94780f7f3f39167dabd7b3f96b8f626ec92e687bd5abf`.
Compared 160 valid emitted encodings against the legacy full reader:
2,348 exact rows, 640 point checks and 1,280 prune checks. Variants
include canonical/legacy and explicit/implicit IDs, repeated IDs,
UTC/fixed-offset time, dictionary/inline text, tied journal sequences,
age filters and keep-last limits. The tied fallback preserves the
already-emitted caller prefix.

The additional focused CLI test created a real checkpoint, reopened
and asserted the retained source was in it, ran the built binary's
ordinary restore command, and reopened to verify the original exact
body and manifest SHA. Both test phases passed on the same code.
This broadens format and app-path coverage; it is not a timing result
or a new engine patch.
