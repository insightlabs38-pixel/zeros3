# DF77 ideas

| id | idea | rationale | next |
|---|---|---|---|
| D77-M | Place manifest records apart from chunk records (a manifest run per segment batch, or grouped by repack) so a LIST page's manifests are byte neighbours | LIST keeps one read + SHA per row (~37% of a 1000-key handler); coalescing failed only because each manifest sits after its own chunks (raw/list-batch-negative.txt) | measure manifest locality after repack first; a placement change touches segment/pack layout owners |
| D77-U | Shared opens of unit stores read every unsealed segment's units (`txnUnitsOf`, ~13% of a read-only open of a 40k-object store) | units at or below the journal prefix only need to match; a per-segment unit offset table (or skipping segments wholly below the ack watermark) would avoid parsing them | section 4e owner; needs the DF75 shared-view proof kept intact |
