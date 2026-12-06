# Follow-ons

1. Native source manifest parse reuse, preserving existing validation
   precedence (read/unmarshal error, length cap, hash, schema/UUID/chunk
   geometry); verify raw/binary manifests with no format change.
2. Move capped digest folding into the occurrence stream. Count all
   occurrences independently of unique entries, protected by existing
   hard limit. Avoid simultaneously holding two full-size vectors.
3. Investigate exact digest-prefix sort without a second vector when
   high-cardinality profiles justify it. Compare one-pass digest
   projection and source/delta shared manifest lifetimes separately.
