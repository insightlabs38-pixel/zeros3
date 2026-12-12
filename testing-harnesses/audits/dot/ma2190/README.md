# MA2190: Signed remote-index layout holdout

Baseline DF81 4074ce8; MA2186 generator. Ten objects, real packs offloaded to an in-process S3 service. Signed 4 KiB range responses use warm remote pages; decoded chunk cache is disabled so they reach the index. Replay either leaves parsed indexes resident or explicitly reloads them every timed request. All 882 timed responses were exact; all 42 arms had zero network GET bytes. This is not an external-network performance result.

Paired median ratios versus stock (CPU / wall / allocated bytes):
- Warm offsets-only: 1.087 / 1.097 / 1.000. Wins 2/7 CPU and 3/7 wall; no demonstrated end-to-end speedup.
- Warm offsets + search keys: 1.035 / 1.048 / 1.000.
- Reload offsets-only: 0.953 / 0.965 / 0.989. Wins 4/7 CPU and wall; allocation lower 7/7.
- Reload offsets + search keys: 1.083 / 1.067 / 0.992.

Choose offsets-only for bounded retained backing, not endpoint latency; qualify the clean layout separately.
