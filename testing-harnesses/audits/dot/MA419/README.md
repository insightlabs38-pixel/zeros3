# MA419: remove redundant executable metadata maps

Drop the unused Go function-name count map and replace the accepted-address hash map with an adjacent-address check after sorting. Duplicate-hash exclusion and alias preference remain unchanged, including same-address ties and zero/maximal addresses. The native metadata and code region arrays matched both variants for two genuine ELF Go images.

Toolchain executable: 20,751 final units, median parser time 10.66 → 7.80 ms, and allocations 6.00 → 3.63 MB. The root test executable has 27,218 final units and also matched exactly. This is parser-only, not replay or end-to-end optimizer speed. Apply isolated native-candidate.patch to MA414 and copy the accompanying test files; use MA419_TOOL_BINARY to set the selected existing Go executable. Native DF45 PASS. Combined qualification pending.
