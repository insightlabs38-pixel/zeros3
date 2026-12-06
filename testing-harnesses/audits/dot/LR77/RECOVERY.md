# LR77 active checkpoint: restored experiment sources

The local comparisons from the previous execution are no longer present. Reconstructed the exact MA125 source at SHA-256 d51fabc313b21d7883d7b5166abeb5ae63cd5533b611f74fa1e8ce7a1151772f from the published DF43 overlay and patches. The whole-run cap + pool alternative is 1f535ffbb3c913733bd1a0825a02fa307670e579d101ede1164beb5df247defd.

Build each source with code/parallel77.py (source and output paths), then gofmt and compile alongside code/screen_test.go and MA125/code/pipe125_test.go. Run the same test binary with LR77_MODE=off, static, dynamic. The helper path borrows existing process-wide block-decoder tokens, uses disjoint destination spans, and joins before exposing data or returning pooled memory. This is a laboratory candidate, not the engine default. No previous unpublished measurements are assumed. Six browser-accessible full PDFs are preserved in raw/browser.tsv.
