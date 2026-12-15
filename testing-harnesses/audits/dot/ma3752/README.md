# MA3752: qualified bounded root FIFO tickets

This clean patch gives each in-memory root admission its own ticket.
A previous incarnation cannot evict the current root, and occasional
filtering bounds discarded tickets even below the cache charge limit.
No changes to root signatures, entry price, storage, on-wire format,
or the order of other live entry types.

Five ordinary and four race groups passed, including quiet mixed-cache
accounting and tight FIFO pressure, 24 durable replacements with exact
signed authority ranges in each lane, B8 cross-format lifecycle, and
DF107 stored/learned integrity. Both Linux builds and exact forward
and inverse apply were verified against one producer identity.
MA3722 prices the quiet churn improvement; stable cache and concurrent
pressure are separately measured on this exact clean stamp.
