# MA3422: exact duplicate detection on only repeated filter bits
Stock active scan allocates a map for every verified row after even one
bit collision, whereas sealed index validation narrows to digests on
repeated bits. Test the same shortlist but preserve the active
scanner's exact first repeated row, valid offset and unit roster.
Price complete scans of four real segment shapes, plus an exact
repeated-record control; open no new path and remove no hash or check.
