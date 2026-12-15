# Clean paging + detached emitted prefixes
Only retain the MA3588 emitted-prefix copy. Compare transient
groups against a slice of the already matched key, but the
response owns only the prefix bytes, not the whole key.
Preserve the signed wire ordering, actual compound marker and
MA3558's part/cursor selection. The primary benefit is
allocation on repeated groups; near-unique timing was slightly
worse, so this is an optional patch, not a broad speed claim.
Go producer/map attestation, Linux builds, signed marker and
reopen controls, and explicit long-key backing check required.
