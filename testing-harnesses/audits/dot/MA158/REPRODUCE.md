# MA158

Use the MA157 selected source (180f30ac…8c90), Go 1.27, and
MA158_CORPUS set to LR92 files matching raw/corpus-sha256.txt.
For virtual decoder tests put src/parity_test.go, bench_test.go and
resident_test.go in the scratch package, generate virtual.go with
virtualgen.py, and run MA158 decode/copy/window tests. The doubling
fixture replaces bench_test.go and adds outputs of doublinggen.py
(generated from gofmt virtual.go). A scratch build with a different
policy is not the preferred engine.

For first-class native reads, apply either virtual.patch or
common.patch to a separate baseline scratch copy, put
native_range_test.go in each package, build baseline and candidates
separately, then alternate pinned test binaries. The range test uses
verified physical format and exact input bytes.

For hot/warm controls generate hot.go and lean.go with warmgen.py
and leangen.py. Include MA157 study modes and native_local_test.go;
use MA157_DICT_INPUT set to LR92 OpenStack.bin. First run
warm_test.go / evict_test.go, then replace warm_test.go with
lean_bench_test.go.fixture for the alternating-key comparison.
For native qualification apply only selected.patch and add
warm_native_test.go alongside MA157's selected test and fixture
support. Change its expected count from zero to one on the baseline
control. Raw double time series are split by line.
