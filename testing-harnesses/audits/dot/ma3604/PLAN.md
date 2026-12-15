# Read-only versions CLI memory: build one output row at a time
After the multipart passes, check the read-only history
command. It materializes the entire versionRow slice and
JSON encoder buffer despite receiving an ordered snapshot.
Try bounded output: format one row, reuse an encoder/one
row buffer, and write through a bounded buffered writer.
Require exact JSON and text bytes, the existing null/empty
shape, order/deletion markers and ordinary output errors.
Measure cumulative allocation and heap observed at output
writes separately with a hash-only sink, not with a full
receive-side allocation. No disk or history format change.
