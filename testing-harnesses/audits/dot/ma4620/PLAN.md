# MA4620: preserve the just-released tombstone at the retention limit
Release retry detection uses the released roster, but the bounded
trimming path evicts the first backup ID, not the oldest release.
A newly released older backup can lose its tombstone immediately.
Test a bounded trim by release event time that explicitly retains
the just-committed ID and restores ID order. Keep the wire, cap,
commit protocol and old-reader lookup unchanged. Validate using
a pure roster test and existing signed release/crash/retry tests.
