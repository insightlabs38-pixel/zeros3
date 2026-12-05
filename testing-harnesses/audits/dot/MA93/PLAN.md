# MA93: exact Parquet recipe allocation and double parsing

Reduce repeated validation in a single operation without reusing state across calls. Independently price header slabs, bounded count reservations, explicit pad and digest materialization, and head sizing. Compare exact wire/accounting/member order at v1/v2/v3, authenticated logical/opaque reads, size/member/limit validation and effects on whole and small ranges. Consider a separate off-wire header inventory pilot only where real evidence warrants it.
