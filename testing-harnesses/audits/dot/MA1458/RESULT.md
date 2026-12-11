# MA1458: avoid duplicate materialization in compact manifest decoding

Two independent test arms: reuse the already formatted object digest for a matching single chunk, and size the text slab from its actual field forms. The combined arm preserved manifest fields (including nil/empty and legacy text), validated row bytes, and byte-identical re-encoding across 648 valid differential comparisons in all decoder modes.

In the ordinary one-chunk full decoder, allocation went **280→168 bytes** and **3→2 allocations**, median 537→309 ns, seven of seven paired wins. Multipart-format ETag with one matching chunk showed the same allocation savings; a distinct object digest did not get digest reuse. Wide and metadata-heavy results were mixed; row-only validation still did not allocate.

The full decoder microbenchmark is not a GET result. The served-manifest parser reads validated binary rows without materializing chunk strings; a separate signed request test targets the common one-chunk slices and the tighter text slab on that actual path. No decoding rules or format changed.
