# MA788: SST metadata block single walk — HOLD

MA787 payload-only LZ4 was enabled in both arms. Native table/index/features and verified key-value rows matched. The single metadata traversal passed the exact restart flag without a second read of decoded entries, and continued structural checking after recording any callback error. No change to recipe layout consumers.

Open-only allocations fell about 10% on the two LZ4 files and 19% on the small Zstd file. Full LZ4 scans allocated only about 1.4% fewer bytes and CPU ratios were 0.991 and 0.956. The end-to-end gate missed; do not port. This uncovered a larger and unrelated Zstd allocation path worth measuring separately in [MA791](../MA791/PLAN.md).