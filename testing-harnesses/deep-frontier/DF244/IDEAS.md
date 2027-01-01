# Beyond DF244
- Repeated and nested fields: Dremel's levels for lists inside a row, with the same IDs and evolution rules.
- A typed generation written as Parquet files once and kept as a derived root of that generation (16zu2), for scans of whole columns.
- Arrow record batches as an answer of `typed/scan`: most of its 170 ms for 100k rows is JSON on both sides.
- An overlay of changed rows that is folded before it becomes the contents, to price 20 scattered rows below 20 leaves.
