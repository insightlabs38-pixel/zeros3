# MA707: closed DF61 signed-path check and measured build split

Pinned closed DF61 `c4525522e59d7de5ab7f4be8dc58f009ffb0bf51` and regenerated the exact MA700 code. The candidate passed two repeats of the four signed single/batch and normal/orphan reserve scenarios plus the original lifecycle check. Fresh-open object state and deep verification were exact. Test binary SHA is included. This lane did not repeat the full suite, the process-cut race matrix or the updated producer source seal; the DF60 patch remains the fully qualified publication.

On this connection the test package compilation and linking took **43.405 s** wall; executing the selected tests from that binary took **0.309 s** wall. A Go package-wide compile is not a test-suite run. Connection remained usable through this split. No finding about idle suspensions, later interruption triggers, or quotas.
