# MA1377: independent DEFLATE on both pack formats

Compatibility supplement for MA1375 (tested source SHA-256 `8b57ce2aefdd122c6b5580c4efb6279fc732ceb5419ad6eda721183417be285d`). Native repack produced 384 genuine hot independent-DEFLATE manifest records in each of pack formats 1 and 2. The test asserted the actual codec and format, verified that the shared reader returned exact logical bytes in the output half of its supplied scratch, and matched each original manifest timestamp. Both reopens passed deep verification and signed 384-key LIST checks.

Passed normally and under the race detector. This covers independent DEFLATE separately from MA1375's preset-dictionary controls. No additional production patch or timing claim.
