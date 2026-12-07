# MA420: reuse operation-local executable read scratch

Share a grow-only scratch between ordinary spans, pointer regions and code windows. Each underlying verified body read fills the complete buffer required by that path; synchronous writers do not retain it. Restart selection, read bytes, emitted bytes and whole SHA verification are otherwise unchanged.

Native whole-file replay of a 17.1 MB Go executable allocated 18.26 → 3.15 MB and took a median 54.10 → 51.91 ms. Six complete hashes and 180 random/boundary ranges matched. B9 restore-edge and DF45 passed. This is the read/restore method, not remote or signed API timing. Reproduce from MA414 and MA420 native candidate with MA420_TOOL_BINARY set to the Go binary.

The selected chain uses all four executable patches after MA415; the original native-candidate.patch stays available for isolated experiments on MA414. Use the cumulative qualification receipts in MA422 for the exact selected source.
