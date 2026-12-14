# MA3102 · Reserve bulk DELETE XML without changing wire output

The standalone patch reserves unescaped field and markup bytes only
when at least 32 response rows are emitted. It does not change row
allocation, escaping, history, or the single-write response path.

Twenty-one focused and twenty-one race groups passed. Each runtime
phase matched 48 independent encoding/xml prefix and boundary controls
and 72 signed HTTP replies, including escape-heavy, quiet and mixed
errors. Existing history/GC, request checksum, and sync tests passed.
Both Linux builds and exact reapply passed. Engine
`d40b38a0ffbbe13f5cd7f37bf7fd927651462b7b`. MA3091 separately
measured allocation (9–29% less); timing did not establish throughput.
