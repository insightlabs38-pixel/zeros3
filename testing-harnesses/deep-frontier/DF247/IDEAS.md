# DF247 ideas (beyond the mission)
- A query over two sources: the batches, late decoding and exact tokens of 16zz9 would carry a merge join of two collections by key prefix
  (orders and their items) without a planner; anything more needs statistics, which an index's run lengths and node counts nearly give.
- Aggregates from nodes: a leaf's row count and a field's min and max could be derived from the map once and kept by node digest, since a
  node never changes. Two generations would then share what both have, and a count by prefix would read the path only.
- Merging rows by field: two sides that changed different fields of one row are a conflict now. Taking both is a decision about the
  application (a check over two fields can break), so it wants to be asked for in the schema, field by field.
- A workspace's changes as a file, and `capture send`, for collections: 16zd's negotiation with the nodes of a records map; recCompare already
  lists exactly the nodes and chunks that the other side lacks.
