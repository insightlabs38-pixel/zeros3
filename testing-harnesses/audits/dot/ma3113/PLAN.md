# MA3113 · History-prune planning without duplicate sorting and copies

Compare two independent changes: consume the already-ordered namespace
view rather than collecting a map then sorting keys, and borrow a
read-only prefix from canonical histories when the selection permits.
Keep non-monotone archive times, unsorted imported history, missing
keys, and exact selected IDs/order. No deletion policy, journal
payload or state change on a planning error.

Use real retained histories in a consolidated namespace, compare
byte-for-byte reports and IDs with the unchanged arm, and check the
retention-order oracle across clock motion and tied times. Treat an
unchanged timing arm as a control before claiming CPU improvement.
