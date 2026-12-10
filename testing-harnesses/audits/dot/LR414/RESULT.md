# LR414: projected Parquet metadata crosses a live cache eligibility threshold

On six producer files, replace the already-validated page-header object with four replay fields, and keep offsets into one validated raw recipe rather than a slice header per segment. The test inflated and reassembled the projection: exact full-file and four range receipts, including fetch stats and real V2+Brotli, all matched. No alternate wire format.

Each 3,458-segment wide root went from **1,470,376 B to 474,640 B** charged, with about **461 KB** independently retained after GC. LR413's intermediate compact representation used 751,112 B. This crosses the existing 512 KiB per-entry limit when the total shared budget is 2 MiB. It does not ensure both parsed wrappers and projected recipes fit simultaneously in that overall budget. MA1107 tests that on actual signed reads.

The inference is supported by [Vortex's offset-addressable metadata layout](https://docs.vortex.dev/developer-guide/internals/serialization) and the separation of metadata from data in [CloudTS, FAST 2026](https://www.usenix.org/conference/fast26/presentation/zhang-kai). Neither is a wire format proposal for this engine.
