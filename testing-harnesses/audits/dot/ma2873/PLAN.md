# MA2873 — Native million-row holdout: reserve, compact workers, and both

Use the default-threshold workload from MA2869, creating runs through
normal native reload. Compare the already-sealed fence against exact
covered-descriptor reservation (MA2870), compact two-reader fresh
identity overlap (MA2871), and their composition. Run inside the same
process at GOMAXPROCS 1 and 2, with entire open charged and test-safe
seeded source exact. Verify signed ranges, native packed bytes, deep
verify, and actual activation. No concurrency/default change yet.
