# MA5032: native qualification for wide active retirement only

MA5024 measured an exact in-memory lock-body algorithm: large wins on
4,096/32 and wider, but regressions on narrow inventories. One pristine
DF123/124 stamp enables it only for at least 4,096 descriptors and
at least 32 actual uncanceled carry entries. This protects canceled
and narrow controls. No snapshot, ledger, pin or durability check
moves out of its original lock.

Native fixture builds 4,160 independent real objects, compacts them
on ext4 into at least 4,096 packs, deletes and prunes 64 while a reader
still holds the old locator, and exercises the wide branch. All 64
physical files stay until the reader drains, then disappear; current
reopen, sampled signed payloads and whole deep verification must pass.
Existing short-width reader, corruption and crash cuts are retained.
Only requested test registrations remain selected; TestMain/init and
test bodies are unchanged. Require focused ordinary/race, two
retire-all controls, both Linux builds and exact patch inverse.
No native latency claim from the isolated selector benchmark.
