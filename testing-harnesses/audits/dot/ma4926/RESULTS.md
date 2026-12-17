# MA4926: per-entry sharing is not yet safe to select

The shared parser matched typed results, count and logical sizes, non-UTC time and mixed identity formats, plus the original diagnostic for every truncated/extra-tail case, normally and under race. On six iterations of 4,096 versions, the totals-only decoder allocated 4.047 MB instead of 8.176 MB and reduced ordinary median CPU from 11.126 to 7.845 ms. These are isolated decoder loops, not whole stats; MA4914 gives the numerical whole-stat evidence.

Do not replace the existing typed decoder with this per-entry method: identical allocations did not translate to ordinary timing parity. At 64 and 4,096 entries, typed wall time rose 1.615→1.775 ms and 7.838→8.253 ms (only 1/5 paired wins in each). Race timing was mixed, not a rescue. MA4930 tests sharing the whole payload loop while retaining the original typed control and exact parser error rules. Neither duplicate grammar nor slower shared parsing is a production selection.
