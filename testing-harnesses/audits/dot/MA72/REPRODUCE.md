# Reproduce MA72

Use Linux, Go 1.27.0, and a local read-only clone containing DF39. The scripts
extract the exact source and the four small checked-in Parquet/SST fixtures.
The nested tar and large COPY table are deterministic. Table and output IDs,
source reads and complete proof are checked in scratch stores.

    bash code/reproduce.sh /path/to/zeros3 Exact
    bash code/reproduce.sh /path/to/zeros3 Bench
    bash code/reproduce.sh /path/to/zeros3 Root
    bash code/reproduce.sh /path/to/zeros3 Race

The candidate diffs in this folder are for independent evaluation on the
recorded pin. Earlier phase-A diffs use larger capacity hints where marked.
The selected version caps premature reservation but retains verified output.
Separate probe and benchmark cases are not full platform certification.
