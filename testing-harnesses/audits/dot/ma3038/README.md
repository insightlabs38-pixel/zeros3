# MA3038 · The independent shared-base improvement transfers to import

Keep incoming parsing unchanged, and reuse the qualified
typed manifest path only for shared delta-base manifests.
On real packed repeat import, shared delta allocation fell
10.07→6.16 MB (−39%) and mostly-unique 18.97→15.32 MB (−19%).
CPU fell 13% shared and 24% mostly unique in the paired
medians, against A/A 1.098× and 1.049×. The full-import
negative control had unchanged allocation and mixed timing.

All 72 import reports, format controls and restored bytes
matched. This supports the shared-base-only reader, not the
typed incoming branch held in MA3037. First-write import
throughput was not measured here.
