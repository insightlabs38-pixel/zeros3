# LR571 | Derive the same raw index during full pack verification

Test-only builder for raw-only packs. Use the existing native verify callback to obtain verified record bytes while the authoritative pack ID is checked. Collect provisional block hashes from those bytes, return nothing unless the full verification succeeds, and keep the index format identical. The test doesn't load a persisted untrusted index or change pack bytes.

Both pinned ZIP releases, two proof grid sizes and three alignments matched the existing native index byte-for-byte in all 12 tests. The standard builder read 3.564–3.572 MB from the pack files; collecting during verification read 1.784–1.788 MB. Standalone scan allocation increased from 0.24–0.37 MB to 1.34–1.41 MB; charging this as a separate cold path is not free. The natural integration point is a scan already scheduled to verify the same pack. File bytes only: the initial 16 KiB-grid read cost would amortize at roughly 22–30 narrow requests on LR569's workload, before CPU, memory, persistence and revalidation.

This is a raw-only control. A mixed codec pack needs the incumbent path or separate exact validation. Source identity, signing and storage layout are unchanged.
