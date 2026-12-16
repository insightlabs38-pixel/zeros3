# MA4292: avoid per-entry FD refcounting and scratch churn in signed LIST

The V2 response checks each manifest for LastModified, deliberately not
filling the serving manifest cache. It already gives every entry the
same packHandles, but manifestCreatedAt releases it on every miss.
Factor holding at most its existing eight serving descriptors until
page assembly and using its existing verified read scratch. Reset a
page's handle set at a pack-state generation change, trim scratch over
256 KiB, and release both before any success/error HTTP write. Do not
relax validation, data ownership or pack-retirement semantics.

Regenerate packed fixtures with dense or alternating physical placement,
signed exact scoped page and delimiter/empty controls. Observe actual
FD acquire counts and both cold/warm manifest-cache behavior, check
that no refs survive to a stalled response, and use normal/race. Report
source counts/CPU/allocation separately. This is a new LIST subsystem
experiment distinct from MA3512's bucket table and MA3558's multipart
listing. Keep winning factors independently rather than stacking.
