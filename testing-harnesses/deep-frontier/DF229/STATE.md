# DF229 state

- Status: active. Contributor slot 2 of group DF228-DF231; DF231 integrates, qualifies and publishes.
- Owner token: df229-01ffbdc0b001. Lease claimed 2026-12-27T09:17:51Z, expires 2026-12-27T10:47:51Z (renewed before expiry).
- Baseline pin: research/next b6d507fdf0a1e8ef82d2e7e3de214e8a8badee58 (DF224_COMPLETE DF225_COMPLETE DF226_COMPLETE DF227_COMPLETE
  DF224_DF225_DF226_DF227_INTEGRATED, all leases released; FF from a2580d87).
- Predecessor slot DF225: COMPLETE, READY 1dbc2e6c and released, published at the pin. No recovery needed.
- Selected mission (adaptive): **custody, direct member copies and eligibility receipts for pooled roots** (section 16zk, DF180).
  Cost map on the pin: (1) a pool's verified copy is deleted by the member's own retention or deletion by number (probe: 2 members,
  3 generations, `VolumeRetain(keep 1)` at both: 2 of 3 roots lost while the catalog said verified; the source is usually chosen as a
  member, since it has the content); (2) every byte of every copy passes the client (read from a holder, written to the member: 2x the
  root per copy over the client's link); (3) "placed" is the client's record, nothing says per root which copies are present, proven
  how long ago, and kept by the member, as a decision (DF228/DF231) would need.
  Alternatives compared: rebalancing on membership change (only `drain` today; policy over the same reconcile, less value than (1)/(2));
  hierarchical failure domains (a name format, small); erasure-coded members (rejected by DF180: a column cannot restore a root alone,
  and protection is DF232-235's ground); proof by keyed witness (needs both servers to read everything; the existing verify covers it).
  Invariants: a member keeps every root that a pool records at it until that pool drops it (retention passes over, deletion refuses);
  a member copies from a holder only by a grant bound to the roots, the two store IDs and an expiry, which opens nothing else;
  a receipt says eligible only for copies present, kept and proven within its age at distinct domains and devices.
  Handoff seam: `poolClient.eligible` / `zeros3 pool eligible` (DF228's decision and DF231's mode take its receipt); grants touch the
  root and bulk-chunk routes that DF231 scopes by owner: the grant check is one function before routing.
