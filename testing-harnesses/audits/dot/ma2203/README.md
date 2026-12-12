# MA2203: Hard-bound idle scratch for the persistent page cache

Four signed lifecycle arms (144 responses exact, every cache image identical): stock, sync.Pool, bounded channels with 2 and 8 retained buffers. Against stock cold-fill allocations were 0.839/0.883/0.847× (paired medians); wall was 1.003/1.112/0.898×, inconclusive. Cold writes remained 77 in each trial. At most two idle buffers observed for either bounded mode, but observed occupancy alone is not a cap. Use the larger MA2206 holdout before choosing.
