# MA3724: measured ZIP table backing, held charge correction

The current estimate (raw and skeleton lengths plus segment
allowances) charged 8,698 B for Pydantic and 48,048 B for SQLGlot.
Counting the actual table backing capacity, segment storage and
unit-header capacity gave 60,912 and 57,536 B. Exact unit-array
capacity reduced these estimates to 57,552 and 56,864 B. These
are retained per-table storage estimates, not total heap or RSS.

At the calibrated 34,792 B cache, the stock arm admitted one table
and reparsed 7 times; both corrected arms admitted none and reparsed
12 times on the same trace. With headroom, both tables stayed present
and all arms parsed twice. Neither charge-only nor the combined
reservation showed a reliable elapsed win. Exact ordinary/race ZIP
ranges matched. No default charge changed. A separately admitted
seeker may still pin the aggregate table through its units; MA3740
isolates that lifetime before proposing another policy.
