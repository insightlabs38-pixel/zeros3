# MA1642: stop speculative prefix reads after an acknowledged abort

DF77/78 `6f3505b4ce112793e6ea6245bd2485b0f8933416`.
Use a valid signed 16 MiB UploadPart and gate its speculative
prefix worker immediately before the first private read.
Commit a normal signed AbortMultipartUpload, then let the already
issued read proceed. Only the candidate tells the worker to stop
before its next read, after the abort journal frame succeeded.

| Arm | Valid part references | Prefix read calls |
|---|---:|---:|
| Stock | 240 | 240 |
| Candidate | 240 | 1 |

The already-running read may still finish; no I/O is forcibly
interrupted. Both persisted aborts returned success and unrelated
signed survivor content was exact after reopen. This is a
controlled work-count result, not a latency or production-frequency
claim. Evaluate the clean patch under the focused race checks.
