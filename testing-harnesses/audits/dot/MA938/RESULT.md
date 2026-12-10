# MA938: two input pages eliminate the single-window reread amplification
Exact same three real-tree Git packs, original logical parse/resolve request counts and bytes unchanged, same native CRC, offsets, object IDs and trailer. Five interleaved pairs each. Backing input is an immutable local file; results are not actual cold physical media or WAN.

- Parse-only two 32 KiB pages: backing ReadAt ratios .021/.048/.057 (curl/nginx/jq), backing byte ratios .279/.524/.572. Exact-overlap-only also cut bytes, but retained about half the backing calls. This fixes MA934's reread amplification without any logical inspection-limit change.
- Structural parse CPU was 1.001/1.112/1.020 for the two pages on these warm file fixtures, and allocation was flat; this is an I/O mechanism, not a CPU win. Overlap-only during Resolve saved no logical or backing reads/bytes on the measured fixtures.
- Keep the candidate parse-only and test on actual ZeroS3 manifest-backed construction after inflater reuse ([MA941](../MA941/PLAN.md)). Disable before random resolution and keep budget meter above the reader window. Do not default based on reduced warm-file call counts alone.
