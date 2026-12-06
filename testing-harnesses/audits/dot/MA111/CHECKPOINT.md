# MA111 exact reader and pricing checkpoint

- 394,446 native CLR table slots across twelve assemblies. Table placement, stable ties, checked short capacity, overlapping fallback and 1,449 physical ReaderAt calls with injected read receipts match baseline for the tested optimizer controls.
- Newtonsoft 13.0.4 table collector (caller buffer preallocated): direct 8.82 to 0.52 ms and source-window 8.89 to 0.78 ms for ordered scatter alone. Typed stable sort without scatter was 2.89 / 2.86 ms.
- All 27,039 tested body locations were in increasing order in their own assembly; 187,668 physical CIL slots. Adaptive first-owner count: 373.9 to 23.3 µs, 295,928 to 0 allocated bytes for Newtonsoft. 11,520 generated alias/ordering/opaque/budget cases exact.
- Native end-to-end and signature count-only comparison ongoing. Save scope and data, no universal speed claim before full test.
