# MA3084 · One completion signal per root-commit submission

Independently qualify MA3081's signal-only candidate. The first member
owns the wake-up; the transaction-group cut already splits only before
a submission, and the commit leader records every member's final
result before releasing any caller. No roster, XML, journal bytes,
admission criteria, retry or publication ordering changes.

Prove a real group waits for all member results behind a blocked leader,
including mixed per-key errors, missing keys, duplicates, exact reopened
history and drained queue. Exercise existing publication-group cut,
journal write failure and panic controls, signed DELETE, race, both Linux
builds and exact reapplication. Do not generalize missing-key timings.
