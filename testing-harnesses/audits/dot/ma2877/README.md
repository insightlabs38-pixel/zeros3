# MA2877 — Compact startup readers under concurrent signed reads

With two processors, a preopened peer served two fixed concurrent
readers while another store reopened the same naturally persisted
1,114,112-row corpus. Seven reversed pairs compared compact fresh
identity overlap against the same sealed fence, without descriptor
reserve. All 2,688 signed peer ranges and all pack bytes matched.

Reopen wall was 0.715× (7/7 wins; range 0.673–0.738×).
Combined makespan was 0.717× and aggregate process CPU 0.980×.
Peer p95 was 0.775× median, but ranged from 0.731× to 1.426× and
improved only five of seven pairs. Keep this a test-backed candidate,
not a worker default. This is a single-process shared-CPU control,
not a claim about cross-process scheduling or production tails.
