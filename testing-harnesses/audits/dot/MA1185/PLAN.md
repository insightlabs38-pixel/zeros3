# MA1185: isolate grouped binary root observations in offload

After MA1183's map removal the selected offload observer still obtains
legacy hex chunkRef strings from each validated binary manifest, then
immediately decodes them for pack lookup. Compare a private grouped
borrow of the already-validated sum roster. Keep the same observer
call site and root/part ordering, exact current/history/snapshot
membership, fallback-reference semantics, errors and pack grouping.
Measure scan, report and real loopback bytes on a wide shared-root
holdout as well as ordinary and small-object controls. Do not replace
every observer, retain borrowed mutable memory, or change validation.
Only after MA1184 qualifies; standalone optional experiment.
