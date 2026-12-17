# DF123/124 immutable audit intake

Read-only `research/next` closure
`f6020da0439d4ae0cfb017bd66b943afba88cefd`, tree
`a7b46c4f1ff0f820b145979b8563351a3002bffc`, engine
`9ad1f5781e42094dc7573beacee8df0a469fac7a`.
The GitHub tree gave 395 root Go inputs. All 395 byte hashes were
matched: 389 reused exact inputs, six fetched by immutable path.
No ref besides audit/dot is modified.

[DF123](https://github.com/insightlabs38-pixel/zeros3/blob/f6020da0439d4ae0cfb017bd66b943afba88cefd/testing-harnesses/deep-frontier/DF123/README.md)
retains LIST descriptors across a page (including evicted-handle
replacement), decodes a common DeleteObjects shape with stdlib
fallback, and avoids copies in presign parsing.
[DF124](https://github.com/insightlabs38-pixel/zeros3/blob/f6020da0439d4ae0cfb017bd66b943afba88cefd/testing-harnesses/deep-frontier/DF124/README.md)
bounds replay-safe client retry, prevents blind fallback on lost
discovery and reconciles a lost versioned commit reply without
resent commits.

Preserve qualification labels: upstream fast passed; full authority
had one DF80 load-sensitive failure and only its strict rerun passed.
Both prior and new engines failed the loaded reproduction at 12/72.
Do not describe that as an all-green authority gate, change its
cadence, or use it to infer a new regression. [MA4764](../ma4764/PLAN.md)
is a new focused baseline, not a full authority run. MA4760/62
retain the independently pinned DF121/122 owner.

[Exact source delta](source-delta.json) keeps the prior remote
carry, stage and offload bodies byte-identical across these pins,
while descriptor release/open and LIST timestamp code changed and
the replay helper is new. This is a source comparison, not runtime
qualification of a prior stamp. Prioritize native validation where
the behavior changed rather than replay every old transport case.

[Native and connector recovery](../run-tools/df123124-recovery.md)
uses shared locks, exact source restoration and verified artifact reuse.
