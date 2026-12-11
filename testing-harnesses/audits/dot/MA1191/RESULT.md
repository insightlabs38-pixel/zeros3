# MA1191: qualify grouped binary observations for offload

Adds a synchronous borrowed digest view at the existing validated
root event. Only cold offload uses it; all legacy observers continue to
receive the original references. Current, history, snapshot and
multipart scopes, digest order/lengths and old/new complete dry-run
reports matched on the three corpus shapes. There is no retained
borrow or validation, encoding, or offload-proof change.

Normal and race gates include the native loopback apply/read cases
(18 exact signed ranges and deep checks per lane), original DF22
offload/read/recall/collect, and exact producer identity. Unchanged
producer keys; both standalone DF69/70 and incremental MA1184
patches reconstructed precisely at zero fuzz. No production default,
external bucket activity, or speed claim. [MA1185](../MA1185/RESULT.md)
contains the separate paired allocation measurements.
