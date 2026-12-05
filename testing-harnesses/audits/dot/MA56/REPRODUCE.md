# MA56 reproduction
Use Go version recorded in raw/environment.txt, Git, Python 3 and GNU taskset on Linux. The tests are stdlib only; the native store fixture is generated from the existing DF24 tests. Use one worker and allow roughly 1 GiB of scratch/build cache if the root package is already cached (more with a cold Go toolchain). Do not run heavy compilers or other benchmark jobs during paired measurements.

Copy this audit directory to writable scratch. Let REPO be a local clone with DF39 and the audit history. From scratch:
```sh
pin=a87a40f288f58495b4ec8049522ff31cd2fb4d43
mkdir -p base full raw tmp
git -C "$REPO" show "$pin:zeros3.go" >base/zeros3.go
git -C "$REPO" show "$pin:go.mod" >base/go.mod
export TMPDIR="$PWD/tmp" GOMAXPROCS=3
bash code/native.sh "$REPO" stock all scratch seen value split presize reserve
bash code/bench.sh
bash code/policy.sh "$REPO"
bash code/prefix.sh "$REPO"
bash code/stack.sh "$REPO"
bash code/keybuf.sh "$REPO"
bash code/native.sh "$REPO" selected
bash code/recheck.sh
bash code/profile.sh
bash code/qualify.sh "$REPO"
```
Original comparisons pin CPUs 2 and 5. Change both to plausible allowed CPUs on other machines; document the changes. Test binary path is per-variant so executable-bound planner caches are generated normally, never copied across identities. The native benchmark clones a prepared authority store out of band and performs one uncontrolled optimizer pass before the timed warm loop. The Save benchmark includes the existing DEFLATE cache write/rename on the local filesystem; it is not an fsync or production persistence benchmark. Fixtures are removed after each measured cohort. Profiles are separate from timing runs, and profiles' extra sample overhead does not enter comparisons.

Independent selected and rejected source patches are against DF39. Apply to a throwaway DF39 checkout with git apply, not to the live development branch. The composed patch includes prior selected MA55/LR36 work; it is verified as a composition rather than a statement of the other branch's integration readiness.

Policy child tests use runtime metrics and fixed bounded allocations rather than trying to cause OOM. Stock intentionally fails on the actual GOGC=off lane and oversized MiB input; each individual patch must fix only its own lane, leaving the other failing. A /proc RSS note is descriptive on Linux, not an admission threshold.
