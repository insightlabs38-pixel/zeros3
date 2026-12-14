# MA3207 · Verify just the authority closure a Copy/Restore uses

Exact DF95/96 owner e2a62797, engine f116e8fe; stamped candidate
dc401f36fc916b0528a7eb0592d617943a663dc5. Whole-store reachability
still constructs its inventory and diagnostics. Only authAvailable
uses the point context. It reads exactly the existing root/children
and preserves the original error and physical component checks.
This deliberately does not include the separate root-size read
optimization from MA3205.

MA3204 measured 58–64% fewer allocations with 512 unrelated
authority records on the point proof; this qualification preserves
semantics and does not claim that ratio for the whole signed request.

16 normal and 16 race top-level groups passed, including both
authority layouts, original Copy/Restore history and zero-copy
checks, source ETag conditions, missing historical chunk refusal,
and global GC failing closed on a missing base. Both Linux builds
and exact forward/inverse passed. No owner branch or format change.
