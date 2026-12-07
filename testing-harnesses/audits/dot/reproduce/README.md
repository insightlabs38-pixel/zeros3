# Rebuild the audit source without touching a checkout

With the closed DF48 commit and these audit files present in one local repository, run:

    bash testing-harnesses/audits/dot/reproduce/verify-df48-overlay.sh

This reconstructs the selected source in a temporary directory, checks every expected SHA-256 and deletes the temporary copy. Pass one path if you want a reconstructed zeros3.go written to a **new** file. Nothing is fetched, no branches are moved, and existing files are not overwritten.

The TSV pins every selected stage through the latest entry. For a repository-level test run with the final source, also apply MA355/patches/df23-tests.patch to the corresponding DF48 test file in your disposable development checkout. See RECENT_DF48.md for any later additions and DF49_APPLICABILITY.md before transferring to DF49.
