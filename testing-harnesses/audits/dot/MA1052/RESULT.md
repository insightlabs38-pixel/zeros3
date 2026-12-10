# MA1052: cumulative windowed-delta portfolio

Qualified on integrated DF65/66 097a411, without changing production branches. Applies exact delta estimate/refinement (MA1035), bounded window anchor staging plus verified uniform fast lane (MA1050 including MA1038), and bounded validated frame table allocation (MA1046).

- All three independent patch archives applied with zero fuzz. Eleven focused cases and six race-enabled cases passed, including exact native sketch plan receipts, both windowed migration/lifecycle controls, exact sparse coded records, table fields, signed reads and dry/publication physical allocation agreement.
- Standalone Linux amd64 and arm64 builds succeeded. Source and binary SHA pins recorded. No full-suite or production deployment claim.
- Apply combined.patch once to the pinned source, or apply the three constituent patches in run.sh order. These are independent corrections; allocation improvements must not be added arithmetically.
- Deliberately excludes narrower index reads (native pack amplification), speculative pre-touch, changed encoder queue depth, frame stride shortcut, unverified near-uniform hint and decoder reorder policy experiments.
