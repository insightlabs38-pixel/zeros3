# MA4622: exact binary root reserve

The candidate reserves the exact wire length rather than guessing the
header size. Across three legal store-ID lengths and 0, 16, 8,192,
65,536 entries, all encoded bytes and the final digest matched stock;
the old reader decoded the same roster in ordinary and race runs.
Arithmetic accepted the last representable row count under the existing
1 GiB limit and refused the next without a giant test allocation.

At 65,536 entries, 4.78 MB of canonical wire used 10.78 MB allocation
per encode stock and 4.79 MB with exact reserve across all three
widths. Timing was mixed, so no speed or full backup claim. MA4642
is the separately staged single-stamp integration check.
