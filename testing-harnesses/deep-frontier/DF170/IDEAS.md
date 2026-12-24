# DF170 ideas (beyond this batch; nothing here was built or measured unless it says so)

- **Journal validation in turns.** A mark still validates the whole journal: 12% of a mark at 60,000 PUTs (development profile), and it grows with history. The journal is the
  authority, not a derived graph, so a sliced check needs its own argument (checkpoints of offset and sequence; what a prefix damaged since means for deletion).
- **Whole-object checks from shared nodes.** `verify -deep` and `stats` still expand each manifest's list. Their cost is hashing and per-object accounting, so sharing nodes there
  only pays for many versions of very long objects.
- **A persisted graph.** Every restart rebuilds the graph by a full scan (1.4 s CPU for 20,000 objects in 15 snapshots, most of it decoding snapshots). Keeping it on disk needs a proof
  that it belongs to the journal position it claims, and costs writes on every mark.
