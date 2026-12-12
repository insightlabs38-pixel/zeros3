# MA1926: Qualify the exact zero-span sketch shortcut on DF79

This one patch extends and supersedes MA1907 for integration together.
A complete byte count proves a buffer is zero after its ordinary
authenticated read. The existing head already examined boundary
windows and one all-zero window. The remaining windows in that buffer
are duplicates. The next-block ring and rolling hash keep their exact
state. Cheap probes can reject, never authorize, the shortcut.

[MA1923](../MA1923/) found 92.60→17.84 ms full-stage CPU for genuine
zero extents in normal PUT data, with exact catalog and run digests.
Authentic and prefix-only controls showed no material change.
The source still reads every byte for SHA-256; no filesystem hole
or physical I/O savings are assumed.

Six focused and five race checks passed, including partial ReaderAt
boundaries, an isolated nonzero byte missed by the cheap samples,
native staged index digests and existing publication/discovery paths.
Both Linux builds pass; source stamp and zero-fuzz reconstruction
are in the receipt. Reproduce with `sketch-zero` from
[the similarity portfolio](../DF79-SIMILARITY-PORTFOLIO.md).
