# MA3020 · Standalone unnecessary peer request cancellation

[sealed-df9293-diff-peer-cancel.patch](sealed-df9293-diff-peer-cancel.patch)
applies to DF92/93 close `619728c8156c3cf814211c0eee9e356c83e35194`.
A definitive first-object error returns exactly the previous
wrapped error and cancels the authenticated B-request context.
On A success the client still waits for B, preserving B-only
errors, parallel read behavior and destination credential
separation. No disk, API, or response-format changes.

MA3018 measured the local delayed-peer error path at
0.4–4.3 ms instead of 127–135 ms. The clean version
recorded 12 A errors and 12 observed peer cancellations
per normal/race phase (before headers and within a body).
All seven focused/race groups, exact reapply, same producer
closure and both Linux builds passed. This patch is
independent of the MA3017 math optimization.
