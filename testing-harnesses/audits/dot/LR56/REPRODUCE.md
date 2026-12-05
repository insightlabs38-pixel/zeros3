# LR56 reproduction

Native source DF41 close commit 0b19341d42fc7d41d35b5f1b88e9794040a7d427 with Go 1.27.0. Get byte-identical input data following LR52 and MA92, MA93, MA95, then create the three additional Arrow Snappy files with the exact logical row edits defined in code/make_edits.py (PyArrow 21.0.0). Complete object+sequence hashes are in raw/producer-manifest.tsv. Never require private source PDFs or seek artifacts outside this branch.

    export LR52_ASSETS=/path/LR52 MA92_ASSETS=/path/MA92 MA93_ASSETS=/path/MA93 MA95_ASSETS=/path/MA95
    export LR56_OUT=/tmp/lr56-corpus LR56_EDIT_ASSETS=/tmp/lr56-additional
    mkdir -p "$LR56_OUT"
    python code/make_edits.py "$MA95_ASSETS/base-SNAPPY.parquet" "$LR56_EDIT_ASSETS"
    # Place leaf_test.go beside zeros3.go from the pinned base.
    go test -count=1 -v -run '^TestLR56Export$' zeros3.go leaf_test.go
    python code/test_tree56.py -v
    python code/tree56.py "$LR56_OUT" /tmp/lr56-result
    python code/warm56.py "$LR56_OUT" /tmp/lr56-cache > warm.tsv
    python code/summarize56.py /tmp/lr56-result warm.tsv

Standalone Python requires zstandard 0.25.0. All byte formats include exact 32-byte digests and explicit record counts. The real native exporter verifies whole original objects, every node/leaf SHA, and stream totals. Flat native topology and bytes are independently reproduced from exported leaves before testing variants. Variant metadata is persisted in a local pack and reopened; each uncached node is read and SHA-verified, and each point result is checked against a flat independent cumulative item oracle. Point oracle returns leaf SHA, logical item count and intra-leaf position; this does not replay physical S3 payload in the prototype. The original full native Parquet replay is qualified separately at extraction.

Costs: sum unique serialized node payloads within one object, plus per-stream root descriptors. Original leaf bodies, other native recipe geometry, pack alignment, and physical locator allocation are excluded and reported separately where observed. The explicit 48 B per node locator is a model, not current engine metadata. Warm cache counts serialized resident bytes (not Python object/RSS), maximum four/sixteen verified nodes; cold tests exclude root read once, with root bytes shown separately. Timings are local Python/FileReadAt controls, not the engine, real media, network or deployment latency. Actual changes have separately regenerated physical Parquet files; artificial insertion/deletion controls splice original verified leaf descriptors without claiming a source-object edit.
