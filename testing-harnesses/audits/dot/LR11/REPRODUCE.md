# Reproduce LR11

    bash lab/run.sh /path/to/zeros3 /path/to/go1.27.0/bin/go /tmp/lr11

Linux amd64, Bash, Python 3 and Go 1.27.0. A scratch directory, standard Git and the exact DF32 commit are required. Use a separate tested checkout for other experiments. Downloads are ordinary public source archives; alternating sources that change compression bytes must be acquired and hashed separately. The script also accepts the exact files already in the scratch input directory. File bytes individually pinned in raw/input.sha256; data are the first 6 MiB after gzip expansion before packing, without extracting paths.

The fixture produces a stock raw pack, authenticates its native read index and range block digests, signs native HTTP requests and serves them through a deterministic local transport. A real temporary local disk cache is used only in the stated disk sensitivity. All request equality claims come from deterministic medians/comparisons, wall timing does not. Costs are the fixed frozen formula; the geometry and disk attribution were added after interpreting the primary holdout, not used to change the gate or pick a winner.

The initial Kube fixture requested 320 KiB, above native raw staging's 256-KiB cap. The aborted attempt and initial freeze hash remain archived. The corrected freeze changes only Kube's raw record length to 224 KiB and reruns all families with unchanged gate, schedules and policies.
