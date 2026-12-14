# MA3249: Reduce allocation inside first-page capture

MA3241 partition improved signed LIST but did not clear the writer
gate because the full pointer capture remains under the lock.
Test a single bounded reserve after the scan has captured 4,096
matching entries in its first 5,120 examined entries. Limit to
large flat first pages and max 65,536 pointers; avoid sparse
preallocation. Snapshot consistency and sorted/truncated results
remain unchanged. Compare partition + normal capture, partition
+ reserve, and duplicate normal capture, using the prior signed
writer schedule and a sparse-to-dense method sweep. No policy change.
