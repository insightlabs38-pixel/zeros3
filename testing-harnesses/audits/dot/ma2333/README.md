# MA2333: reuse small native block-table scratch

LIMITED: candidate and control both constructed the scratch object and passed it to the parser, even when the selected policy did not use it. This added an escaping allocation to both stock labels and to out-of-range candidates, so the apparent 4-to-1 parser allocation count overstates the saving against the actual stock parser. Corrected comparison is MA2336, which constructs scratch only for eligible candidate block counts.

The format validation remained identical and all 17,280 signed status/body checks matched. Traffic medians were unchanged. Whole-process allocation-count differences were about 1% or less in the range lanes; wall and CPU varied and one whole-control contrast was anomalous. Preserve as method and correctness evidence only; no standalone patch selected from this run.

Run `bash ma2333/run.sh` after restoring the pinned engine, MA2328 and prior generators. Restore raw log by joining ordered gzip/base64 parts, decoding, gunzipping and checking SHA. The separate parser counts and paired receipts are included.
