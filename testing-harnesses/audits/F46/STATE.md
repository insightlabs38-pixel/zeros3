# F46 state

Status: complete (F46_COMPLETE). Verdict and results: README.md.
Owner token: 6afdebd1dc9afd7f11d479cbbd0b13e2
Lease: released 2026-12-22T10:34:53Z (renewer stopped at 10:34:53Z; last renewal was to 11:30:01Z).
Branch: audit/f46-typed-roots-sparse-volume, directory testing-harnesses/audits/F46 only, base 71678f1da.
Engine pin: research/next acf2bf82de896654b4f975ba9620f85de9106e7e (DF125_COMPLETE, engine blob ced17be5), partially
qualified: validate.sh fast failed 1 (TestDF125PlanSegments, fixed, not rerun); authority on 32305cb8 failed 1
(TestDF107ZipSeekFeature, test-only fix, not rerun); native lane 114 pass. The previous closed tree f6020da0 also has a
failed authority gate, so no cleaner pin exists. No final DF gates, broad race or full qualify were run (out of scope).
Predecessor: F45_COMPLETE close a6071fc0f verified 2026-12-22T07:09:37Z.

## What exists
- patches/01-engine-volumes-and-snapshot-file-view.patch and 02-focused-tests.patch (git format-patch on the pin,
  author insightlabs38-pixel); 01 alone builds; both apply cleanly and reproduce the tested zeros3.go byte for byte.
- code/: workload builders, external arms (qcow2, raw copy), run_arms.sh, summarize.py, select_dev.py,
  merge_into_engine.py, lab tests (*.go.txt, build tag f46lab, copy beside zeros3.go as _test.go to run).
- raw/dev, raw/hold (jsonl + summary.md), raw/scale (jsonl + 64 GiB commit profile), raw/view, raw/tests.

## If resumed
Nothing is open. Follow-up work is the R1 commit-cost fix and R2 graph awareness in README's adoption plan;
beyond-scope ideas are in IDEAS.md. Workload images and data trees lived in /home/user scratch and are not kept. Sources: dev Go trees from Ubuntu
golang-1.22/1.23/1.24-src packages; held-out CPython Lib from python/cpython tags v3.11.11, v3.12.8, v3.13.1; held-out
distro trees from 19 Ubuntu noble release-to-updates packages (code/mk_distro_trees.sh); view lab adds a Linux
torvalds/linux shallow sparse checkout of 2026-12-22 (net/netfilter, include/uapi/linux/netfilter*). Images and
histories are rebuilt by code/mk_*.py. Atlas zip read as data only (sha256 69cef844...).
