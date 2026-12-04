# MA16 reproduction

Use Linux amd64, Go 1.27.0, Bash, Python 3, and a clone containing the tested DF32 SHA. These commands build detached/readable scratch input only.

    bash code/run.sh /path/to/repo /path/to/go /tmp/ma16-ab
    bash code/index_fit.sh /path/to/go /tmp/ma16-ab
    bash code/retained.sh /path/to/go /tmp/ma16-ab
    MA16_PICK_INDEXFIT=1 bash code/integration.sh /path/to/repo /path/to/go /tmp/ma16-root

Five alternating matched pairs per primary patch. The retained-window check runs separate processes in alternating order and samples the same first prepared window. Integration uses the affected root subset plus targeted race cases, not the whole repository suite. Any excluded alternative is noted in the report and can be rebuilt independently with the corresponding diff.
