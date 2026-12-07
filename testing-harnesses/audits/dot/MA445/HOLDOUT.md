# MA445: official zlib release holdout

Freeze the Lua/nginx patch before loading a third natural family: upstream zlib 1.3.2 and 1.4. Download the official tarballs and compare their SHA-256 to the publisher's release checksums. The files are inputs, not committed. See [older archive](https://www.zlib.net/fossils/), [1.3.2 published hash](https://www.zlib.net/?source=dplot), and [1.4 release and hash](https://www.zlib.net/).

Chronological same-key PUTs, matched archive options and exact proof. Stock total while retained: 3,395,584 B, 28 old CDC pieces. Candidate: 2,318,336 B (−31.7%), zero old CDC pieces, with old output represented against the newest raw release. After prune, stock and patched packs both 1,515,520 B; store totals differed by one 4 KiB allocation. Reported optimizer encodes 6→9, wall on this one run 2.58→3.39 s. Candidate and stock whole/history/range and final deep verification passed. The tradeoff survives this independent release family. Go vet and standalone build succeeded on the patched DF48 overlay; mixed-family and targeted race/producer qualification remain separate.

Reproduce by copying the included holdout source, downloading both exact archive hashes, and running `LR222_INPUT=… go test -count=1 -run '^TestMA445HeldOutNewestCompiledBasis$' -v`. Set `MA445_CANDIDATE=1` on the patched overlay.
