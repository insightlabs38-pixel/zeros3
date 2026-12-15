# MA3984: pin integrated DF110/111, read-only

The owner closed DF110 and DF111 together at
`aad58753eed8bee18da5e77d9fccb7a55d18a853`. Exact root tree
`53ad1ad2f3369392267d8d91ab157d40cd61d2b2`, engine
`f5d66b7ca7c1fbc9c8c08b4dd808d8e2d145e62e`. The 379 root
Go/module blobs differ from the previous exact owner in only
zeros3.go and the two new fixture files. Verify every blob.

Independently run the eight direct tests, producer, race for the
eight and Linux amd64/arm64 after the existing serial DF108/109
queue; don't import the upstream full suite as own proof. No
dataset or model execution. Keep all previous stamps and evidence
pinned. Research next emphasis: Huffman fallback intent vs actual
record bytes/CPU, kept ZN7 window/range amplification, managed
read cost and memory-first spool cutoff behavior. Remote branch
`research/next` stays read-only; only publish to audit/dot.

The managed-fixture path was not a root Go input. Its exact gzip
blob is pinned separately by hash and validated before the four
fixture-dependent ordinary tests. The earlier five ordinary PASS
receipts are preserved; only the missing four are rerun before
the independent race and cross-build lanes. Dependent campaigns
check the completed owner marker rather than restart a failed one.
