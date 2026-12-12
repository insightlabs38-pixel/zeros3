# MA2337: exact clean borrowing replay under read phase changes

Runs clean MA2334 with only a test switch at startup disabling the borrow arena for two identical stock labels. Underlying DF82/83 cold repack, signed request data, physical backend, and whole chunk budget are common. Eight clients at 1 Gbit/s shaped loopback, 2/8 MiB caches, nginx and zstd source-derived data, 12 waves alternating whole objects and repeatedly requested 4 KiB spans without reopening. All 20,736 statuses, bytes and Content-Range values matched. Each shard’s summed charge stayed inside its normal limit.

The clean patch fetched 4.6–7.7% fewer remote bytes and made 12–13% fewer backend GETs across all phases. At 2 MiB, its first whole wave after ranges still fetched 16 KiB (nginx) or 64 KiB (zstd) more than stock, replicating the narrower promotion tradeoff. Some wall times improved, but the two zstd 2 MiB stock arms diverged sharply, so no broad latency claim. The separately qualified MA2334 patch is safer than a fixed carve-out for whole-cache eligibility, not a guaranteed win for every workload.

Run `bash ma2337/run.sh` with the earlier pinned generators and fixture hashes, then `python3 ma2337/analyze.py ma2337/raw/native.log`. Restore raw log by concatenating the gzip/base64 parts in order, decoding, gunzipping and checking the SHA.
