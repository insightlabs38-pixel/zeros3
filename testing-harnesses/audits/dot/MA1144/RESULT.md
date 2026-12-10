# MA1144: one validated pass through descriptor lengths

**Advance fused offset construction to native replay, not direct integration.** Exact closed DF67/68 decoder on real file-derived Gear chunk arrays and a wider synthetic case. Candidate preserved decoded SHA/length rows, all offsets, bytes consumed, and re-encoded bytes on every valid test. Seven shuffled single-thread measurements. No storage format change.

- Width check alone: paired median 0.897–0.978× time on the six real-shaped inputs; most retain the same allocation, small arrays occasionally one allocation less.
- Width plus fused offsets: 0.807–0.896× paired median on the six real-shaped inputs, 0.871× at 8,192 refs. Large-allocation sizes are unchanged; retain one synthetic and one wide archive control. Run-to-run noise included outliers in the tiny fixtures. These are parser-only results, not end-to-end CPU.
- Fused needs independent signed/race confirmation and should be tested both alone and with MA1143's larger cold-root allocation win. MA1146 measures the four combinations before deciding whether to maintain a separate native patch.
