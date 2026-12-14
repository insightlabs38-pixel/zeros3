# DF92/93 independent audit handoff

**Preferred:** [MA3030](ma3030/README.md) at audit commit
`b022987fa36f879fbe70b5ae88173e82d93791e3`. Apply its one
patch at integrated `619728c8156c3cf814211c0eee9e356c83e35194`,
engine blob `bcdd973656f44d850732d9949b40186f7c7b0b07`. Do not
stack independently stamped patches. This is not merged to
`research/next`, `main`, or the Duet branch.

| Independently qualified component | Observation |
| --- | --- |
| [Direct reachability counts](ma2998/README.md) | Wide shared queries 45–47% less allocation and 51–55% less CPU. [Mixed-serving gate](ma3001/README.md): all 3,000 signed responses exact, interleaved GET p95 +3.9%, within gate. |
| [Snapshot catalog proof scratch](ma3002/README.md) | Warm descriptor scans 89–91% less cumulative allocation even compared with page-buffer reuse. Every distinct page still freshly verified per scan. |
| [Bundle planning](ma3010/README.md) | [108 whole bundle outputs](ma3007/README.md) exact; changes-only CPU 31–69% lower; on 183 MB mixed full, CPU flat and allocation lower. |
| [Sparse delta list](ma3015/README.md) | Saved 1.75 MB allocation per sparse/unchanged export in test. Dense and importer paths unchanged. |
| [Exact diff math](ma3017/README.md) | 54% lower local CPU for equal 16k-chunk unique lists. Signed response and remote behavior preserved. |
| [Peer-cancel error path](ma3020/README.md) | Controlled first-peer missing-object case released the unused peer read in both header/body delay lanes. No general network latency claim. |

[Bounded warm-catalog sizing](ma3028/README.md) and the [exact single-digest diff](ma3029/README.md) are now included.
The preferred composition passed 31 focused and 31 race groups,
exact reapply, unchanged producer closure, and Linux amd64/arm64.
The branch does not claim a fresh full root-suite run. Reuse
receipts through the [read-only resume classifier](recovery-pack-audit/README.md).

Not included: [physical read reordering](ma2994/README.md)
missed the foreground gate; [uniform smaller scratch](ma3008/README.md)
slowed the wide legacy control; [adaptive reservation](ma3016/README.md)
failed a phase change. [Read-side bundle verification](ma3031/PLAN.md) and [lazy payload diagnostics](ma3032/PLAN.md) remain independent follow-ups.
