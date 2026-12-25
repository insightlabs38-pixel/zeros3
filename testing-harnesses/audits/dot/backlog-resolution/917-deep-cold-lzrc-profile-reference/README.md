# Unit 917 DF76: actual deep cold archive encoder budget
Separate test-only DF167 knob at the native LZRC constructor, consistent across native dictionary trial and final pack encoder. Existing default depth16/nice48 compared to depth24/nice48 and depth32/nice64. Actual authentic Go/ELF/DEX/scientific/CLDR and holdout wheel windows, disjoint 512KiB/2MiB panels where sizes allow, real CDC chunks, native cold stagePack with ordinary dictionary selection and fallback. Three rotated repetitions per profile, actual complete physical pack bytes and record encoding, wall/process CPU and allocations measured separately from complete native decoder verification; same-profile stored-record digest/codec deterministic; all decoded original chunks exact. Experiment estimates cold storage/CPU tradeoff only, no new mode or production default. User-defined economic admission remains separate, and current decoder unchanged.

## Result
# Unit 917 DF76: actual deep native cold encoding budget — held selective
Exact current DF167 test-only constructor mode applied to actual native dictionary trial and final encoder. Five genuine families ×512KiB/2MiB ×3 modes ×3 rotated reps =90 complete verified native cold packs, actual whole physical pack bytes including dictionary and fallback; every native decoded payload exact, every same-profile stored-record digest deterministic. Intended compressed wheel was smaller than the minimum window and skipped (do not count it as tested). All executed panels passed.
Depth24/nice48 and depth32/nice64 vs current depth16/nice48 respectively:
- Go: 512KiB −0.52/−0.85%, 2MiB −0.48/−0.73%.
- ELF: −0.12/−0.19%, −0.18/−0.17%.
- DEX: −0.07/−0.09%, −0.16/−0.21%.
- scientific NCEP: approximately −0.004% both sizes/modes.
- CLDR: −0.82/−2.85%, −0.74/−3.53%; at 2MiB depth32 encoder median CPU 708.7→1162ms (~1.64×). Allocation and timing variability retained in raw receipts; Go small first arm host variation not an efficiency claim.
Most families negligible. Real CLDR benefits from a deeper cold pass but storage saving must justify CPU and read behavior on independent text workload; not enough for universal deeper default or user-facing knob. Preserve negative findings and strong narrow follow-up candidate, distinguish compressed wheel skip. No native patch.
