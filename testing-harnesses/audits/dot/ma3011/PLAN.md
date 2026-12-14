# MA3011 · Don't materialize shared manifests the exporter discards

Changes-only export writes only novel manifests; current merge
still materializes a shared-manifest slice and discards it.
Keep exactly the same merge and digest agreement checks but
don't retain shared rows when exporting. The importer must
retain them and revalidate every base manifest as before.
Measure sparse, unchanged, and dense edits on valid native
snapshots; verify identical emitted bytes and reports.
