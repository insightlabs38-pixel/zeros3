# Exact wide native run routing: ACCEPT previously qualified 2379, independent #521

Corrected reference compile and focused qualification 0. Exact DF231 actual state-run writer output, 16,384 and 131,072 real-source-backed rows, SHA-checked native index 1,024 and 8,192 blocks. Every selected block list matches stock, and selected real rows match exact byte commitments across native verified blocks. Same literal candidate routing as 2379 native patch, including native sentinel/inverted bound controls.

For 8,192 blocks, 3 paired repeated kernel measurements (medians):
- Narrow 1,024 queries: 294.907→5.498 ms, 10,528 bytes allocation both.
- Mid 1,024: 81.403→1.180 ms, 1,983,072→147,072 B.
- Wide 1,024: 101.337→4.333 ms, 39,123,296→2,295,680 B.
- Whole 64: 138.424→0.664 ms, 87,905,792→4,194,304 B.
At 1,024 blocks exact routes and benefit also present; whole allocation 10,763,776→524,288 bytes, narrow unchanged. These are isolated routing overheads only, not whole signed or remote query gains; earlier signed Django native panel is near parity and timing is noisy. Native exact qualified earlier 2379 normal/race/producer/replay0, final a10020fd5cd513c9e1d774e7416bdcc23d4adda7 SHA256 8eaef1bf0656e0a1e6a31552c0c636d21a7fd7b558013d019761313702db2177. Accept the existing native patch once, justified by large actual checked index scale and no changed record/query semantics. Original study remains immutable; this is the acceptance successor, not a second patch.
