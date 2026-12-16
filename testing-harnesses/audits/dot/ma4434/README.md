# MA4434: actual duplicate-pack dependency differential
Durably published three-tier packs with shared chunks plus distinct
pack-local chunks, matching full production pack classes (counts,
byte fields and moved mask). Appended redundant warm copy needed
1 candidate class, trailing warm retirement 0 surviving classes,
first warm copy retirement 1, loss of the whole target tier all
16 survivors. A requested-tier change or removing roots touched all
24. Normal/race. Retirements were snapshot masks only, no physical
reclaim. Treat this LR1058 validation as a dependency result, not a default.
