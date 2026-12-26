# Ideas beyond DF213

- Ranges of rows inside a row group: facts per block of rows, handed to readers that take row selections (arrow-rs, DataFusion). A Parquet file cannot say it, so it is another interface.
- Facts for other formats in the CAS, by the same key: Zarr and TensorStore chunks, columns of CSV objects, tensors by norm.
- A planner that proposes how to rewrite a table (sort order, row group size) from the facts and the conditions that were asked, and says what it would save before anything is written.
- Facts signed with the commitment they belong to, so that a client can use them against a copy of the content elsewhere.
