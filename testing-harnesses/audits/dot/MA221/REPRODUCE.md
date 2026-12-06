# MA221 reproduction

Start from exact selected MA220
989b2782a7a83541b3048a59e4647fad0b53bdd02da431b7fd315fbc404edb7d,
on closed DF45. Use Go 1.27.0. For timing, run code/lab.py on that
source with explicit output path to scratch zeros3.go (before gofmt),
then code/split.py on the generated source, then gofmt. Copy the
native_sort_test.go.txt as a native test. Run TestMA221NativeLargeBundles
with two logical CPUs. Its paired variants read the identical
byte-verified fixture and differ only in sorting. The initial pilot
used the pre-split worker and first-gated MA220 preview; final split
panel preceded the tighter kind-count gate. In the tested high-unique
fixtures the tighter gate follows the validated ordinary sort;
the release candidate was built and tested on the exact tight gate.

For qualification apply patches/selected.patch instead on clean MA220,
and copy exact_native_test.go.txt as a root test. Focused race includes
the gated 49,152-row native parser exercise, normal bundle/delta/
changes-only tests, crash staging, and the exact DF45 producer guard.
Run standalone go build and file go vet. See raw logs and source/binary
hashes. Native benchmark fixture uses deterministic seeded bytes and
small manifest-declared chunks, not representative real metadata sizes.
