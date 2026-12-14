# MA3214: Signed multipart LIST under real part replacement

Measure stock/optimized/duplicate stock, interleaved in one test binary
and one warmed signed loopback HTTP fixture. Seed 10,000 typed roster
entries from one genuine stored body instead of doing 10,000 fixture PUTs;
the measured writes really overwrite part 9000 via signed UploadPart
and verify the returned ETag. Every signed LIST response body must match
the stock baseline and represent precisely the first 32 records. Report
dispatch-to-response and scheduled-to-response p95 separately; this is
not a WAN, restart, or all-production workload claim. No first-page
upload policy or production change here.
