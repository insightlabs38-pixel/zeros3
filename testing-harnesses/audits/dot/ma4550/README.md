# MA4550: wire-backed locator layout probe

One real 768-record pack generated a 135,184-byte index. All 2,306
hit/miss and endpoint queries agreed with the parsed structs, including
payload bytes, kind and exact slice capacity (ordinary and race). Auxiliary
backing storage was 30,720 bytes stock, 6,144 at stride 1, 1,536 at stride
4, and 384 at stride 16. The underlying wire size was unchanged.
Eight rotated equal-work lookup loops had ordinary medians 75, 69, 74,
and 73 ns respectively, with overlapping samples. These are only
isolated wall measurements; no served-read speedup, cold parse timing
or cross-shape result. Race timing is not used as performance evidence.
Try eliminating the auxiliary array completely only where every payload
length is equal; otherwise keep the uncomplicated stride-1 locator.
