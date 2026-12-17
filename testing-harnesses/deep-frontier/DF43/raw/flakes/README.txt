Hook lane (ZEROS3_G1_RETIRE_ALL=1), 8 concurrent processes x 20 runs each, binaries: A = DF42 engine 018bfc88 test binary,
fin2 = DF43 engine 5f0c4694 test binary.
TestFB10JournalCursorAndBenignX14: DF42 2/160, DF43 2/160 (same signature "at cut=34x stale=true lost acknowledged state");
isolated 0/12 both. DF37 LEDGER already lists it as load-sensitive (background checkpoint vs truncation). DF43 does not
touch the journal, checkpoint or cursor code.
TestFB03_ConcurrentSinksLinearizable (hook, isolated, 12 runs): DF42 3/12, DF43 4/12 (DF42's acknowledged hook-only flake).
