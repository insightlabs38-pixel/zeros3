# MA2927 · Standalone deterministic grouped handle close

MA2925 observed 256, 512 and 768 lingering handles across three
retained closed stores. The lifetime fix returned immediately
to zero, preserving exact bytes and new open behavior. Qualify
the clean patch on original DF91 without other experiments.
Match existing publication→authority-index lock order, stop
reloading the closed instance, and close only this store's handles
after queue drain. Preserve the on-disk state and unrelated caches.

Native ext4 test retains closed Go objects, then verifies another
open peer keeps all of its own handles and serves exact ranges.
Race concurrent active reads with Close and require no reopened
descriptors afterwards. Confirm signed bytes, group lifecycle,
cross-process operations and producer, both Linux builds. Do
not lower process FD limits or make an exhaustion claim.
