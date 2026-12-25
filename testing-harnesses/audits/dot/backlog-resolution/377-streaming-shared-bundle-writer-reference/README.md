# 377: Streaming exact multi-root bundle writer
Strong held independent DF151 reference on exact owner source 41fabe8c60e7769a411d3dde0321347790e42840. Successor to 363/365: k-way native sorted logical digest merge, same native full record proof for every source record, exact byte equality for duplicates and wire digest order. Two reusable wire buffers and one native decoded record, one digest group at a time, disk spool for unique record bytes and per-root delta memberships, stream bitset or varint membership chosen exactly as original wrapper, stream prefix/suffix and original full SHA. Output byte-for-byte identical to prior verified wrapper, directly read by 365 native in-place mixed-root reference. Inputs must be stable; existing native input bundle indexes remain resident, so this is bounded payload streaming, not fully bounded total metadata.

| Native actual volume roots | Original native bundle bytes | Exact shared bytes | Old wrapper wall / alloc | Stream writer wall / alloc |
|---|---:|---:|---:|---:|
|7|28.396MB|4.063MB|1.382s /133.5MB|0.719s /82.4MB|
|33|133.869MB|4.091MB|4.320s /505.2MB|2.943s /351.0MB|

At33 exact unique wire records252 vs6204 input copies; spool4.075MB plus per-root compact temporary membership. All exact native full root reads and complete source deep proof. Actual mixed snapshot/volume/tree 6 related, disjoint control and all7 again byte-identical prior wrapper, direct native record/index view exact full selected roots, including real source volume, edited forks and renamed file tree. No public format or new native bundle writer adopted yet; next stable-input producer contract, streaming native validation metadata, bounds, direct source generation and recovery format qualification. Measurements local single paired runs.

Reproduce scale panel with original prior365 helper file renamed back to .go (or use mixed-modified helper) and this test + seal199 helper, exact source. Mixed-modified helper is stored as .go.txt to avoid duplicate test declarations; rename it to .go instead of original helper to execute TestBacklogStreamBundle377Mixed.
