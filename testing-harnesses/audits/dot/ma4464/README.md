# MA4464: actual small Parquet Bloom filters already inline
Two genuine regenerated LR1074 files, 16 stored Bloom filters and 32
byte-exact native signed filter/header ranges plus whole files, normal
and race. Filter intervals are all inside inline recipe framing:
2,362 full-filter bytes arrival, 506 clustered, with no external
frame-component demand for those filter intervals. Not a claim of
zero recipe I/O. No producer split warranted on these small cases.
