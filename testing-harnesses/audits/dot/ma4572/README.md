# MA4572: actual signed digest-only manifest batch feasibility

Over a real local ZeroS3 peer, 384 encoded manifest identities
were replayed through native point fetch and an isolated signed
batch handler with no client-known lengths. Both normal and race
gave identical verified bytes and missing outcomes. Three absent
rows and one legitimate 8.64 MB row took their existing point
path. Stock made 384 requests; the 32-entry batch made 12 batch
requests plus those four point requests (16 total). Exact digest,
decoded UUID, bounded framing and complete response end are
checked; no staging or repair publication occurs in this lab.

The intentionally 1 ms paced serial loopback runs are not a
production parallel speed comparison. MA4584 uses equal workers
and challenges the fallback rate. The demo route is not installed
in the engine; discovery, protocol rollout and persistence remain
separate decisions.
