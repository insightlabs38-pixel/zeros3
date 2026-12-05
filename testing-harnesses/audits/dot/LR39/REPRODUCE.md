# LR39 reproduction

Use Go 1.27.0 and Python 3 in scratch. Use a clone with DF39 a87a40f288f58495b4ec8049522ff31cd2fb4d43 and MA60 close 715a3bf89ce170d8c30cb2ed65bc1f993149e932. No dependency beyond the Go standard library. No production store changes. Expected source is in raw/source.sha256. Keep PDFs out of the branch; SOURCES.md records the sections and raw/reading-receipts.tsv the matching public text fingerprints.

```bash
bash code/reproduce.sh model "$REPO"
bash code/reproduce.sh bench "$REPO"      # CPU_1=2 CPU_2=5 unless unavailable
bash code/reproduce.sh native "$REPO"     # always runs DF32 and MA60 counterexample
bash code/reproduce.sh race "$REPO"
# Optional large families. Regenerate LR37 and LR34 fixtures via their
# published REPRODUCE.md, then point to the parent of the named store:
LR39_TEXT_ROOT=/path/to/LR37/tmp/native-fixtures \
LR39_GROUP_ROOT=/path/to/LR34/wide_fixture \
    bash code/reproduce.sh native "$REPO"
```

Bench alternates order and CPU within two named isolated CPUs across four pairs, measuring nine deterministic input shapes. Sample nanoseconds from the native comparison are diagnostic, not isolated timing evidence. Large fixtures are copied fresh before each test. To test the strict control, independently run the MA60 strict prototype at 32,768 transitions (MA60/raw/strict-quality.txt). The MA60 stress case carries modeled prices rather than 1 MiB of physically reclaimed filesystem allocation. The DF32 integration applies and reopens both deck selections and runs byte-equal whole/ranged reads and deep verify. Holdouts validate graph plans and full stock comparators; they do not publish. This is preserved prototype code rather than a production engine patch.
