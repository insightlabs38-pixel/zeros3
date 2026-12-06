# LR107: isolate post-durable acknowledgment wait

MA169 grouped consecutive part writes without changing the durable
format but did not stabilize mixed p95. Test the current dispatcher's
full-drain acknowledgment policy separately from fsync cost: measure
elapsed between each slice's durable-and-applied point and whole-drain
notification by part/root, host/follower, ambient/shaped, P2/P4. Construct
a real serial abort fence that holds notification of an authenticated
earlier group without changing apply or replay. Read modern primary work
on splitting foreground notification from unrelated background work.
No production change. If the wait is material and reproducible, next
test notification of completed followers, without reordering journal
writes, releasing the attached leader early, or weakening panic handling.
