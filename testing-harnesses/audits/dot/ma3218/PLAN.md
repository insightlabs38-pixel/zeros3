# MA3218: Durable dense/sparse multipart roster proof

The earlier restart smoke used fewer than 128 parts, and the live
10,000-part pressure test seeded roster metadata. Close that gap:
publish real signed parts across the optimization threshold using
dense and widely spaced slots, overwrite actual slots, and compare
every binary reply for post-restart pagination to the untouched stock
method and pre-restart signed bytes. Distinct ETags and exact stored
part count are required. This is orderly journal replay, not crash
injection or a throughput claim.
