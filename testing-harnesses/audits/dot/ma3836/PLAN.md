# MA3836: compare stateless CAR length calculation with lazy index
The extent loop allocates an encoded varint just to count its bytes.
The same bit-length expression is already used in ZeroS3's Parquet
codec. Price allocation-free length geometry independently and
with the measured lazy index. No retained fences or cache side state.
Compare actually index-hot, just parsed, and cold metadata, for real
native v1/v2 header, late, index and whole clips. Check exact length at
every varint transition, including zero and MaxUint64, and exact outputs.
