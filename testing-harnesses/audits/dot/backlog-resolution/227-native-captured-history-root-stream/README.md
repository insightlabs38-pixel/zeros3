# Native streamed captured-history root deltas
**Accepted independent native patch** against exact DF143 f668c49236441474132e17cf0bc7d65d3a42db9d, engine 3d05fc612d4e227357a8d0bd4158ee6c2b34d80a. Exact replay engine f0d518634b5fa2df88d2dd6f7803c72710691dce.

Graph delta updates previously materialized both old and new archive lists even though only manifest UUID and digest are used. Candidate traverses identical captured mutable/frozen/persisted sources. Overlay rows visit directly; persisted rows use the existing complete namespace history scan, exact error handling, full field/framing checks, owned UUID strings and same root/tier/digest accounting. If either scan fails, the not-yet-applied private delta is discarded through the same error/fallback path. No reachability proof, history mutability, root identity, deletion, format or policy change.

Actual native stores with 64 keys ×64 and32 ×256 retained history entries, each generation persisted, four epochs of overwrite and precise retention per trial, ordinary incremental graph mark required (not fallback), full independent root/chunk/manifest/UUID/lens oracle after each. Two rotated runs each lane.

| actual history shape | stock/candidate median ms | allocation bytes stock/candidate | allocated objects stock/candidate |
|---|---:|---:|---:|
| 64 ×64 | 12.99/9.45 | 7516468/5125900 | 49354/24837 |
| 32 ×256 | 19.42/17.05 | 13865044/8933204 | 94572/45410 |

8 paired mark observations each shape: time -27/12%, bytes -32/36%, object allocations -50/52%. Full exact native deep verification and ordinary retained-row retirement. Final candidate race lane reruns both actual graph panels, then four concurrent captured-root readers with native writes, prune, generation swap and independently compared old/current captured identities. Compiled DF45 producer identity passed, independent byte-exact replay verified. No full gate or strict native retire-all claim.

Reproduce using native.patch and the listed Go test files on exact owner. Go1.27 GOMAXPROCS=2. Run TestBacklogHistory227CaptureDelta in both lanes. Candidate-only TestBacklogHistory227ConcurrentRoots plus TestDF45ProducerIdentity and the graph test were run under race. Stock/cand builds and alternating raw panels, final race, source identity and exact replay included. The independent LIST slab from224 remains a separate patch; this candidate does not require or modify it.
