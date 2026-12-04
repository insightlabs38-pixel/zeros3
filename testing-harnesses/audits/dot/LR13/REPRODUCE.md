# Reproduce LR13

Use Go 1.27.0, Linux with procfs, Python 3, the stated source commit in a local ZeroS3 clone, and idle loopback. Run the phases separately and do not run timing with other builds. All servers bind loopback and check native signatures. The runner does not deploy anything or use external endpoints for tests.

Pass an absolute binary path and an absolute input directory with six named archive files. Upstream URLs are in [LR8/DATASETS.tsv](../LR8/DATASETS.tsv); hashes are in [raw/inputs.sha256](raw/inputs.sha256) and [raw/fresh-inputs.sha256](raw/fresh-inputs.sha256). The dev case is generated. The physical test uses temporary stores and never writes the repository’s core file.

```bash
bash lab/reproduce.sh /path/to/zeros3 /path/to/go /path/to/scratch /path/to/inputs
```

`holdout.tsv` and `gate.tsv` show the original frozen rule. Memory limits, fresh repeats, request write forwarding and the sampled allocation profiles are separate followups that cannot override it. `raw/*-*.receipts.txt` preserve unedited per-case logs with original names. Times and RSS are measurements, not deterministic golden bytes. The variant is generated relative to the archived MA23 seven-change selection, not applied on bare stock. The pinned transport release test is copied intact into its standalone package.
