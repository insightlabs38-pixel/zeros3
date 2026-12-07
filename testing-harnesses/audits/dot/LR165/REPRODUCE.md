# Reproduce LR165

Run `python3 code/placement.py` and `python3 code/holdout.py` from the published folder. Holdout imports the identical physical-cost primitive. Both runs use seed pins, 4 KiB pages, a simplified fixed record/pack overhead, and optional rewrite only under a 60%-live criterion. They assert that no estimated layout drops any live data. The oracle sorts by known binary survival at this cut and is not causal; actual tagging policies would need independent future evidence.

For native receipts, see MA272: exact current and retained versions, st_blocks by major directory, explicit raw repack byte metrics, and deep live-set readback on ext4. The model does not predict durable latency or host disk power-loss behavior.
