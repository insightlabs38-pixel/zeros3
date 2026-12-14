# LR877 · Physical-page amplification of actual packed cache ranges

Use the actual LR873 packed index and the exact requests from its own
optimizer sessions. Equal logical checked bytes may touch different
4 KiB pages if packed entries straddle boundaries. Compare separate
files, the exact packed order, and a modeled alignment rule that pads
when a small entry would cross a page or a larger entry is unaligned.
Count both repeated touched pages and distinct demand by scope; index
initialization is separate. No cold-device timing or
filesystem readahead inference from this extent-only replay. Use the
fixture's own trace so keys from other builds are not mixed.
