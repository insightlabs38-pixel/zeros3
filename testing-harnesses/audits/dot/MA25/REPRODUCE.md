# Reproduce MA25

Use Linux amd64, Bash, Python 3 and Go 1.27.0. The clone must contain qualified DF32 923d85ad260e35c603cdb0a66255267dc7682605 and the published MA23/MA24 patch bundles. No external test corpus is required. The complete run builds separate source variants and uses only isolated local signed test stores.

    bash lab/reproduce.sh /path/to/zeros3 /path/to/go /path/to/scratch refs/remotes/origin/audit/dot

The script generates reference functions directly from the known input, applies reversible candidate patches with exact source comparison, and compares stock to final. Production wire hashing, full proof checks and descriptor decode are unchanged. Core code is published as a patch, not applied to audit/dot. Alternatives should not be combined unless the manifest says so; two compete for the same row merge or encoder.

Timing lanes use 5 matched alternating reps: micro profiles, native fresh endpoint windows, direct snapshot followup, tiny hint and join isolations, and selected slow configured link. Allocation statistics count the process, not just the client or the wire. Warm buffers and process scheduling can affect wall time. The control body hashes are logged from proper local signed POSTs for all qualifying window sizes and should match between stock and selected. Ordinary unit/race, standby source pointers, verified signed reads, and targeted carry-over do not replace a live-head suite.
