# DF245 ideas (beyond this mission)
- Order statistics in inner nodes (rows below each child) would make estimates exact and give counts of ranges without reading leaves; it
  needs a node format of its own, since ZRN1 nodes hold keys and digests only.
- Postings grouped by equal tuples (one row, a compressed set of record keys) for fields with few values: the status index of the order
  table repeats its tuple 55k times and prefix coding already hides most of that, so the gain is in cut nodes, not bytes.
