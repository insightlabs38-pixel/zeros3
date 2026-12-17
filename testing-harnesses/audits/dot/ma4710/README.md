# MA4710 complete: exact evidence for a bounded reply-shape guard

The test-only DF121/122 variant keeps encoded bytes only if their
allocated capacity plus one page is no greater than the outcome
array's owned storage. It intentionally ignores shared version IDs
and error strings. A wide initial response still marshals once, even
when its replay cache chooses the typed representation.

Signed initial success/error replies and all retries matched at
widths 1, 31, 32 and 128, normally and under race. A separate typed
fixture kept sparse responses encoded and the shared-error and
shared-ID responses typed; the cached result did not run the
operation again. Existing timeout/expiry semantics were not changed.
This proves the selector and reply bytes in the fixture. It does not
estimate real sparse-traffic frequency or support blanket promotion.
