# Reconciliation

Pins: source a87a40f (DF39 close); research/next fa57fbe5 (DF40 active, phase E heartbeat; DF41-44 not closed, so no
later optimizer to compare against); main 2ac9caba (unchanged check); audit/dot 54e3191d (read only).

| Prior evidence | What it says | How F21 step 1 fits |
|---|---|---|
| DF17 survivor horizon | Production keeps the newest version CDC so a survivor never pins a superseded base; the opt-in horizon prices post-prune closure exactly. | Same cost seen from the other side: once v uses b, b is closure, not optional. Step 1 charges it (net_after includes b after the arrival). |
| DF15/F17 stranded bases (F17-003) | Bases kept alive only as dependencies cost +16.7% on one family; rolling retention 2-8% over clairvoyant. | Consistent: keeping a base that one object needs costs about as much as the object saves. |
| F18 root-aware discovery, cross-key bases | Cross-key bases matter (same-key-only discovery lost 31% on one holdout family, F18 queue). | Step 1 lets the optimizer use every live key, so (b) is the best live base it finds, not same-path only. |
| DF20/21, F19 write-time economics | Encode at arrival moves benefit earlier, does not avoid later work; a verdict (sketch) did. | Retention also moves cost earlier: it prepays the arrival's bytes. |
| DF27/31/37 maintenance | Online passes, fixed floors, hot keep packs. | Not exercised: lanes use offline passes on fresh stores. Layout preservation is an exclusion. |
| DF33 context selection | One selected dictionary beat multi-dictionary sets. | Not re-run (no new lifetime or recurrence hypothesis); excluded. |
| DF38 managed backups | Protected roots hold bytes until explicit release. | A base already held by a protected root is live, not a reservoir entry; the bound's price-difference exception. No backup path touched. |
| DF39 revived bodies | Fixed unservable revived bodies after a pass swap. | Every RES lane read back exact, including history-only bases deleted after their put. |
| DF40 (active) | Qualification phase on research/next. | Not touched; no lease or branch of DF40 changed. |
| F19-003 path dependence (DF41) | Incremental states plan worse than from-CDC on some families. | Step 1 plans every state from CDC, so it measures the better start; path dependence would add noise, not headroom. |
| F20-009, F20-010 | No-prune buys nothing on in-order histories; a sketch cannot rebuild a base. | Step 1 is the out-of-order case F20 could not rule out; its answer is the same for bytes. |
| Dot LR24 (pack geometry) | Packs larger than the rewrite budget strand dead bytes; 1 MiB ingest targets cut final allocation 81-84% at a 4 MiB cap. | Stranded dead bytes are involuntary retention: physical source budgeting, not prediction. By the bound they cannot pay in bytes either; F21 does not change LR24's operator profile. |
| Dot LR27 (tiny-object metadata) | Metadata, not payload, dominates small stores; history grows on identical-body updates. | Step 1 reports total allocation (metadata included) and payload separately; both give the same verdict. |
| Dot experimental patches | Not production. | Not used. |
