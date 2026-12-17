# MA4900: aggregate unchanged native-window accounting

Candidate only if MA4898 confirms post-GC liveness and signed parity.
From pristine DF123/124, store three totals rather than the full source
descriptors of equivalent objects after the existing validation and
identity decision. Consume the same totals at the same point after
transfer/commit handling, not earlier. No wire/format/auth/identity or
precondition changes. Changed descriptors and failures are untouched.

Native tests: unchanged whole window plus mixed changed commit on
two signed real stores, unchanged and byte/chunk/transfer accounting,
signed range from the changed destination, conditional ETag and missing
chunk plan. Preserve focused namespace replay/fallback/cross/race.
