Use exact MA205 code and the official DF45 native suite fixtures required
by df24Lab and b5Text, in disposable isolated modules.

1. In a copy of zeros3.go, apply trace.py and copy the desired
   *_trace_test.go.txt as lr134_trace_test.go. The whole variants
   also log the complete-pass bool at entry of (*rgPlanCache).finish
   as "L134 fin true" or "L134 fin false". Set LR134_PROFILE for
   broad/scoped or LR134_GOROOT to the Go installation for whole traces.
2. Run python3 replay.py trace-*.log; repeat with LR134_SIZE_STRESS=1
   for the separately recorded synthetic size injection.
3. In another isolated copy apply native_variants.py; use a native
   policy test with LR134_MODE=lru|first|value, LR134_BUDGET in bytes,
   and LR134_GOROOT pointing at the actual Go distribution. Wide
   budgets are 32768, 131072, and 524288. The control label takes the
   exact LRU baseline path. Wall times are diagnostic only.
4. Join LR134N by trace and epoch, check plan signatures and workload
   counters. The replay is a fixed access sequence: it accounts an
   admitted rebuild immediately when native entry size is known.
