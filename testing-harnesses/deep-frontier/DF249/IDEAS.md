# Ideas beyond DF249

- One bit per dimension in the page of links: a walk would compare by popcount and read codes only of what it keeps; fewer code pages when cold, and faster without SIMD.
- Rows of a collection of embeddings numbered by place would let the source itself keep near vectors together; then the rows read for an answer share blocks.
- A graph over the entries of many indexes (one per tenant or month) would choose which to ask, as a catalog of partitions does for files.
