# MA4554: retain offload indexes without a decoded entry array

On the 768-entry native fixed-width fixture, the verified wire is directly
searchable and all 248 resident entries still fit. The two backing arrays
fell from 41,144,192 bytes to 33,525,632 bytes (7,618,560 bytes saved)
at the same resident count; the fixed-width index has no auxiliary array.
With varied native raw-record sizes, the compact locator uses one native
integer per entry (6,144 bytes), retaining 188 indexes with 33,500,096
charged bytes, including index and locator arrays. Map/allocator and live
external references are not bounded by that charge. Both fixtures checked
768 exact payload hits and interior misses in ordinary and race runs.

Standalone patch: same index version, wire, SHA, admission order and
read paths, except the bound now accounts for the owned locator. It
passed the signed real-offload holdout normal/race, two Linux builds,
one producer stamp, exact application and exact inverse. No throughput
or field-prevalence claim; the distinct working-set cliff is MA4556.
