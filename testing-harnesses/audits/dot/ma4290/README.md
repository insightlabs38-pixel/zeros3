# MA4290: exact packed derived offsets, with a measurable lookup cost

For validated virtual descriptors with at least 32 refs and an endpoint
within 32 bits, store two absolute offsets per existing word. No added
slice/header, wire-format change, or modification to the digests or
lengths in the authenticated ref sequence. Small and >4 GiB descriptors
keep dense full-width offsets. The fallback is read-only.

Normal and race each verify 297,445 exact seeks through bounds and wire
round trips. A real 323,731,456 byte virtual component references 8,192
authenticated ordinary chunks; 256 range cases each on loose and sealed
placement match bytes and source demand, including 215 verified source
fetches in either layout. For an 8,192-ref descriptor the derived table
is **65,544 → 32,776 bytes**. Lookup in the padded 65,536-query fixture
was **4.62 → 5.01 ms**, with no wins in eight pairs. Do not confuse the
offset-only cost or savings with physical storage or S3 performance.

One pristine producer stamp, both Linux builds and exact inverse.
Hold until cache-root heap and representative endpoint results justify
the extra lookup cost. LR1038 explains the design alternatives.
