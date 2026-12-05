# MA66 reproduction

Use Linux amd64, Go 1.27.0, Python 3, and a scratch checkout containing DF39. Copy this directory to a writable workspace. Do not point tests at a live authority store. Set `MA66_CAPTURE` to the LR40 [fresh feature cache captures](../LR40/REPRODUCE.md), and `MA66_FIXTURES` to the LR37 [fresh generated stores](../LR37/REPRODUCE.md), not an already-warm copy. Tests build DF32 internally. Plan-cache fingerprinting binds seeds to the binary that created them, so never share warmed seed directories across variants.

```bash
export MA66_CAPTURE=/tmp/LR40/tmp/native-captures
export MA66_FIXTURES=/tmp/LR37/tmp/native-fixtures
bash code/reproduce.sh kernels "$REPO"
bash code/reproduce.sh resident "$REPO"
bash code/reproduce.sh native "$REPO"
bash code/reproduce.sh warm "$REPO"
bash code/reproduce.sh shape "$REPO"
bash code/reproduce.sh rank-replay "$REPO"
bash code/reproduce.sh qualify "$REPO"
```

Set `CPU_1`, `CPU_2`, `NATIVE_CPU_SET` and `MA66_BUILD_CPU` to cores allowed by the current sandbox. Use new scratch seed stores on repeats and do not compare timing across different CPU sets. Cold/warm phase sampling is instrumented only in test builds; the actual patch has no trace hook. Long full-store matrices and race qualification may need several minutes and several GiB of compiler cache. Exactness gates compare the full normalized plan, native cache counters, and canonical authority bytes; elapsed ratios need not reproduce exactly across hosts. Source and scope hashes were frozen at claim.
