Initial independent candidate compilation failed before any panel (`regression_test.go:7:2: "fmt" imported and not used`). Correct only the test import, retain original fixture, candidate and failure diagnostics. Retry exact same source candidate using fixture-import and separate out-import receipts. No inference about native behavior until execution.

Corrected fixture selector uses TestBacklogNativeRemoteDiskIndex1901 (identical test body, explicit selection matched the already queued command). No candidate edits.
