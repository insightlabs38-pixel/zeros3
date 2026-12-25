# 419: native handoff existing readers

Exact owner DF151 source blob 41fabe8c60e7769a411d3dde0321347790e42840.

DF142 verified handoff: native existing read-only handles continue through ordinary writer-stopped HandoffSeal. Tested 128 and 2048 objects, three repetitions, exact preexisting and new shared reads, new mutable open refused while sealed, cancel exact. Initial expectation of reader-gate refusal contradicted native implementation; corrected test retained. From close/seal/new-open timing 0.99–1.26ms for 128 and 5.66–8.16ms for 2048; no actual interruption required for existing read-only handles. No same-process mutable downgrade or new native protocol. Owner behavior retained.

Reproduce using exact owner engine, Go1.27, GOMAXPROCS=2 and ZEROS3_BACKLOG_251_ROOT fixture root.
