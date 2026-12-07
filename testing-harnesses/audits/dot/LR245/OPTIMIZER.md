# LR245: native archive optimizer leaves the official ALP and BSS objects in CDC
On f7457e63858b14944bea2dc6f0009405c4c3f916b2a15fd878e0ab8d0acaa620, the scratch archive policy with representations enabled and minimum group/object size set to one offered two options normally and four with Splice. For both fixtures, both plans chose CDC (the existing content-defined chunks), not a semantic Parquet representation or splice. Apply changed zero objects and reported zero failures; reopened whole and ranged reads were exact and native deep verification passed.

The ALP structured recipe's size increase observed in [the interop experiment](README.md) was not imposed on this native store. The optimizer check validates this small single-object corpus and explicit archive controls; it does not establish the behavior of larger ALP histories or claim physical packed bytes from the logical fields.

Use the same pinned Apache files, set LR245_INPUT and run `go test -run '^TestLR245ALPOptimize$' -v -count=1`. No default change. A future native ALP format implementation would need held-out producers and stored-range economics, not just a passing decimal decoder.
