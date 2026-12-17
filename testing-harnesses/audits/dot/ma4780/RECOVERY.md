The first compile had an unused test import and did not run.
Stock/candidate normal and race later completed. The launcher
was edited while the runner held it open; Bash exited at its
closing loop after all four required phase receipts had landed,
leaving no completion marker. Individually verified both exact
executable SHA-256s, both passing test log hashes, the pinned owner,
and matching ten result rows per test before restoring the
completion marker. No completed lane was rerun. Do not edit a
launch script while its process is still reading it.
