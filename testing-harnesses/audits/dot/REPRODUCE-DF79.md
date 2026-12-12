# Reproduce DF79 audit results outside the original workspace

Use a Linux checkout with the DF79 close and this `audit/dot` branch
available locally, plus Bash, GNU tar, Python 3, and the official Go 1.27.0
distribution with its source tree. Select unused work directories on
ext4 when reproducing physical-storage measurements.

From the repository (replace `/path/to/new-work` with a new directory):

```sh
git fetch origin research/next audit/dot
git show origin/audit/dot:testing-harnesses/audits/dot/reproduce-df79.sh > /tmp/reproduce-df79.sh
bash /tmp/reproduce-df79.sh "$PWD" origin/audit/dot /path/to/new-work storage
```

Targets: `combined` runs MA1851, the current integrated carry patch; `storage` runs its earlier MA1831 checkpoint; `plain` runs
MA1839's compressed carry checks; `preset` recreates and runs MA1840's
three-arm actual preset consolidation benchmark. `raw` reproduces
MA1855's standalone staging patch and `coverage` reproduces MA1850's
standalone exact-group dictionary patch. `verify` uses the combined
MA1870 deep Verify and sealed scrub patch. Append `--prepare-only`
to create the source and exact Go compiler corpus without compiling.

The script extracts only pinned root Go/module files into a new directory.
It never switches the supplied checkout, rewrites an existing workspace,
publishes a commit, or touches the repository's live branch. It verifies
the original engine blob, regenerates and checks the LR596 corpus, and
either applies the selected standalone patch with zero fuzz or generates
the test-only engine. All seven preparation modes was tested
from fresh, fetched read-only refs and reconstructed byte-identical
engine sources from the original runs. Preparation is not a fresh
test or build result; the original receipts are in the audit folders.

Additional modes: `parity` runs the standalone parity generation and
restore qualification; `authority` runs the private serial scratch
qualification for authority bodies; `verify-all` applies the single
integrated patch and runs all four selected verification scopes.
The last two modes also prepare the pinned net/http tar automatically.
Use a fresh private work directory for each mode.
