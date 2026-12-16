# MA4198: independently qualify fixed sample indexes for large fully live raw packs

MA4184 fairly charges both index paths on native packed records. The 65k
fully-live sample saves ~0.5MiB and ~7% in that panel, while half-live can
trade CPU back for the allocation win. Gate a clean candidate to fully
live raw sealed packs of at least 16,384 records; open-segment estimates,
short packs and partially live inventories keep incumbent operations.
Verify the threshold around 16k on actual sealed packs, exact incumbent
float bits, selected budgets and sampled bytes, and upstream raw repack/
quiet-segment stage controls. Both Linux builds, one pristine producer
stamp and exact inverse. Hold for evidence if the 16k holdout regresses.
