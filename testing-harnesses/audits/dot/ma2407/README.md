# MA2407: multipart part-list pagination without sorting under the store lock

Independent of the active sync/replication and verification changes. The baseline builds and sorts every part number past the cursor while holding the store's shared mutation lock, even for a short page. Compare direct numeric lookup and an ephemeral 10,001-bit stack bitmap against the original map/sort. No persistent index or per-upload metadata is retained. Keep full order, replacement semantics, marker/lookahead, empty vs truncated results, and true part bounds. Compare dense, sparse, mixed, late and tiny cases. Run actual signed pagination, invalid query, replacement and restart controls in each candidate. Timings are for the Store listing under its normal lock, not measured concurrent HTTP latency.


## Result

The exact page matrix and eight genuine signed cursor, invalid-query, replacement and restart checks passed. Median isolated ListPartsPage at 10,000 dense part numbers and a 32-entry page went from 639 µs and 82,176 allocated bytes to 0.65 µs and 256 bytes for numeric lookup; the bitmap was 75 µs/256 bytes. At a late marker with a 1,000-part page, numeric was 21.7 versus 192 µs and allocated 8.2 versus 90.1 KB. On the 128-part spread case the bitmap improved 2.16→1.46 µs, but numeric scanning regressed to 6.74 µs. At eight parts both unconditional paths lost (the numeric probe especially); the full 10,000-part traversal used 81.9 versus 163.8 KB for either trial.

These are five microbenchmark samples per arm under the method's existing lock, not measurements of signed HTTP or concurrent writer latency. The standalone MA2410 experiment combines a small-roster stock path, a bounded exact numeric lookahead, and an ephemeral bitmap with stock fallback for any unusual saved part number. It avoids adopting a policy that blindly enumerates a sparse roster.
