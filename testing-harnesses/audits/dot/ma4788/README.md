# MA4788: signed live DeleteObjects holdout

Current DF123/124 owner f6020da0439d4ae0cfb017bd66b943afba88cefd.
One timed signed 64- or 256-key live DeleteObjects on each fresh
ext4 store, after signed PUTs outside timing. Six rotated rounds
(two controls and one MA4776-mechanics candidate) per size and lane.
Across 36 trials in each lane the XML matched and the signed batch
left no visible objects on reopen, retained the sampled histories
and passed deep verification. The single-file test uses signed PUT
rather than the full suite's test-only PutObject adapter.

At 256 keys ordinary median heap allocations were 864/864→769 KB
and allocation counts 5812/5811→5289. The candidate used fewer
allocations than both controls in 6/6 rounds at both sizes and
in both lanes. The ordinary 64-key byte result fell inside the
control span; do not infer a general byte gain from that case.
The candidate beat both timing controls in 2/6 and 3/6 ordinary,
0/6 and 4/6 race at 64 and 256. **No robust live latency win.**
Actual logical journal growth was 8,718–8,782 or 34,872–35,128
bytes per request across fresh histories. These are not device
writes and do not establish physical I/O savings. No change in
format, fsync policy, or default.
