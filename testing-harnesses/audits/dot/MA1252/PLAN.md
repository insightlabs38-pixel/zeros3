# MA1252: isolate client allocation from the local S3 receiver

MA1246/MA1249 use the full signed client with an in-process origin.
Run the same three positive upload paths against the ordinary test
S3 receiver in a child of the same Go test binary, listening only on
loopback and using fixture credentials. Measure parent-process
allocation through preparation and transfer, not receiver allocator
reuse or client peak RSS. Keep exact native pack SHA, response request
count, two-pass/one-pass attribution and full signed readback. No
external origin, change to production signing, or retries claim.
