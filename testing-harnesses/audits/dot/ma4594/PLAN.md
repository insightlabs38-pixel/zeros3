# MA4594: validate serialized registry capacity before owner intent
The registry read-back has a 16 MiB bound. Apply that same check to
the next serialized registry before persisting owner intent or
dispatching the conditional replacement. Verify refusal exclusively
on the patched function with a legitimate large in-memory roster,
without sending it to any backend. Recheck current management
crash/release/owner flows for successful records. No registry format,
retention, or read-limit change.
