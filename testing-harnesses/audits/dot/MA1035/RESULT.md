# MA1035: clean delta estimator and refiner patch

Qualified patch against integrated DF65/66 097a411. No test instrumentation in the attached patch and no change to format, scoring, or proof checks.

- Combines exact single-pass structural stats and borrowed contiguous sample (MA1031) with cached rank literal count, lazy result copy, and literal-match scratch (MA1033). Uses the already calculated estimate rather than MA1031's interim rescan.
- Six focused test cases and four race-enabled cases passed. Exact dry/apply graph SHA receipts from unchanged source matched on jq, nginx and curl; reopened object reads, deep verification and signed 4 KiB ranges matched. Three additional archive-based estimator traces and 348 direct structural inputs remain in the focused suite.
- Standalone Linux amd64 and arm64 builds passed; hashes recorded. Native costs from instrumented MA1033 are component observations, not a product latency promise. No full-suite or upstream merge claim.
- Patch is a reusable audit artifact. Apply with zero fuzz against the pinned source; run the native scope and then the target branch's milestone tests.
