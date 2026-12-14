# MA3276: Skip the dependency DAG for a flat proof pass

Apply the [forward patch](sealed-df9798-flat-proof-schedule.patch)
to owner `0fdbf475832f35958a30492e6ac991f73e5df0e1`,
engine `aa73397937384e88f2646b2417ef8ce3327ffb0d`. Result engine
`ae12846e5494a1382cbd49d548195a3aa726a80b`; the
[inverse](reverse-df9798-flat-proof-schedule.patch) restores exact owner
bytes. This is a separate optional source patch; do not stack its
producer stamp with the remote or multipart portfolio.

The existing record-load loop now notes whether any loaded record
declares a base. Otherwise the proof worker uses the existing list
index without allocating a graph or order array. A dependent set still
uses the unchanged graph. The local job drops an unused first-base
digest. Full-body verification, issue order, proof memory budget,
payload bytes and storage format are unchanged.

Normal and race lanes both passed six groups. Ten valid pins passed
all complete checks; a missing record and a mislabeled body each
kept the incumbent's exact single diagnosis and nine good proofs.
The multi-base and damaged-history controls, both Linux architectures,
producer check, exact forward reapplication and inverse passed.

[MA3272](../ma3272/README.md) priced an isolated 262k flat graph:
35.93→2.10 MB allocated with the standalone trial prepass.
That's not a measured maintenance improvement. [MA3279](../ma3279/PLAN.md)
prices the clean patch on actual durable pins and a delta holdout.
