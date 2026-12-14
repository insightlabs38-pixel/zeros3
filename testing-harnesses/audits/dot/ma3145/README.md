# MA3145 — standalone duplicate-piece pricing shortcut

Current DF95/96 engine `f116e8feb7e5f94ae39034b7d017d6f2b774aee7`;
qualified successor `def4b42f0ed219ea792aaa1b1e5bec199290d8e3`.
Reuse the existing "counted this stored component" lookup to avoid asking
for existence twice, while preserving accounting on its first appearance.
Missing-component pricing, staged records, read spans, selected order
and actual write verification stay on their original paths.

The earlier instrumented MA3135 generated fixture used 36→9 actual
existence checks; a natural curl lane had 80 distinct pieces and still
made 80 checks. No broad CPU claim. MA3145 compares against compiled stock
for eight exact staged/existing/warm cases in six ordinary and race
groups each (producer, first search, plan cache and background reads),
and passes exact reapply plus Linux amd64 and arm64 builds. Use by itself
on the pinned owner; do not stack separate producer-stamped patches.
