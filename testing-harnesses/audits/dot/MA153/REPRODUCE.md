# Reproduction

Base source SHA-256 56266bd7406e1395cdff76cc208225b42bfa52cff4cb2b3865ab5769d5f218f
(MA152); optional independent table patch produces
f76ad3909111ed013e94204604878b676014b3dc9fc32d1447366f256d5a7694.
Apply table4-screen.patch in a scratch package only, or regenerate with
encodeProd153.py and gofmt. The native153.py and summaryModel153.py
construct temporary probe hooks for model tests, not engine candidates.

Use keys153_test.go for model/native observation/retained cells,
encode153_test.go for exact table and word-parallel controls, nativePlan153
and nativeTable153 for alternative read models (separate packages),
buildPlan153_test.go for complete build-and-summary parity. The maintained
frozenPlan153_test.go writes a single fixture directory in a scratch
workspace: export MA153_FIXTURE_ROOT and TMPDIR on the same filesystem,
run TestMA153FreezeFixtures once in the base binary, then run
TestMA153FrozenNativePlanCosts in both binaries over the same sealed files.
Expected 3 shapes × 2 binaries × 4 rotated process cohorts × 5 repeats.
Do not compare report hashes from independently recreated stores: the
initial report comparison found varying pack IDs between fresh fixtures.
Use frozenStats153.py for exact frozen receipts; names include cohort IDs.
Go 1.27.0 amd64, two workers, pinned CPUs, no dependency/tool added.
