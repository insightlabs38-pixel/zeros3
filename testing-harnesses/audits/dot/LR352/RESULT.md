# LR352: resemblance grouping saves space, but independent lookups pay too much

1,766 original MA678 cache records verified against native CRC-32C and independently inflated. Every candidate pays the same exact-identifier index, is fsynced to ext4 and decoded exactly by full key before the 4096-read weighted random trace. The trace is deterministic synthetic over authentic entries (not the optimizer's actual ordering); two repeats bracket with native. Total matrix: 56 cells and 229,376 exact measured retrievals. No production patch. Grouped/solo alternatives bind the entire compressed frame's reconstructed bytes by SHA-256 and exact descriptor bounds. The reference compares captured exact native frame bytes after input CRC validation; this is not a Go cryptographic timing benchmark.

| Family | Native-frame bundle | Best 32 KiB similarity layout | Best 128 KiB similarity layout | 32 KiB decoded byte amp / CPU floor vs slowest native |
|---|---:|---:|---:|---:|
| Babel | 98,304 | 61,440 | 49,152 | 17.8x / 9.0x |
| Svelte | 204,800 | 139,264 | 135,168 | 33.8x / 10.5x |
| TypeBox | 856,064 | 520,192 | 458,752 | 26.2x / 11.2x |
| Vue core | 688,128 | 503,808 | 319,488 | 10.8x / 5.7x |

Charged ext4 file blocks include both payload and persisted index. Similarity layout beats plain kind sorting at fixed size in all eight family/size cells. The 128 KiB alternative amplifies reads more. Independent same-level solo recompression only saves 4–7%, including costs, below the preregistered improvement. The group proposal fails its CPU gate without requiring a survivor run. MA680 survivor identities only partially overlap this capture because these are distinct optimizer stages, so applying that mask to MA678 would not be a valid exact post-prune reproduction; use the full matching MA680 captures in a future stage. Stronger alternatives: independently decoded preset dictionaries or a small decoded-group cache chosen on verified chronological reuse, neither proved here.
