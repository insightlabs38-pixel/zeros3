# MA1664 | Batch decoded list entries only when the first page has a bound

Same exact native list matrix as MA1663. Compare stock, reservation plus cursor reuse, and reservation plus page-owned decoded-entry storage with and without cursor reuse. Decode every field with the incumbent parser; decoded slots remain owned by the returned list. No change to namespace row or manifest validation.

With only reservation plus decoded-entry batching, the 48-list mix allocated 97,331 vs. 109,440 objects without a suffix and 97,701 vs. 109,811 with a suffix. Cumulative bytes were about 3.8% lower than stock but about 31 KiB higher than reservation plus cursor reuse. This measures cumulative allocation, not retained heap. All 72 native listing digests and 144 signed controls matched. Move to signed full-page measurement before deciding whether to retain the extra lifetime machinery.
