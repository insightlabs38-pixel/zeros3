# DF102 ideas (genuine future research only)

| id | idea | evidence | test |
|---|---|---|---|
| D102-1 | Dictionary-seeded LZRC screen (`lzrcRepeats` primed with the trial dictionary) for cold tiers rich in compressed members (png/zip/jar) | Not frozen before held-out, so not adoptable: −0.14% bytes on `held`, −0.015% on `heldpng`, for ~+1% cold CPU; 0 bytes on all 8 dev families (raw/d76s-screen-records.jsonl). | Freeze it as H1 (≥0.05% fewer bytes, ≤+1.5% cold CPU) on a fresh image/archive-heavy corpus that neither DF76 nor DF102 used. |
| D102-2 | Binary-tree (bt4) LZRC match finder | `find` is 33–41% of cold CPU and is bound by chain-walk load latency (raw/prof-cold-bin-find-lines.txt). | Only if an archive or deep tier appears that tolerates a new matcher. Differential test against the hash-chain parse output size. |
