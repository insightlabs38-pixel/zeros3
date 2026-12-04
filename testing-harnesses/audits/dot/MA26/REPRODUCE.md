# Reproduce MA26

Use Linux, Bash, Python 3 and Go 1.27.0. The exact tested DF32 source is 923d85ad260e35c603cdb0a66255267dc7682605; later development heads are not assumed compatible. Use a local clone containing that source and the adjacent MA24 and MA25 published patch history.

    bash lab/reproduce.sh /path/to/zeros3 /path/to/go /path/to/scratch refs/remotes/origin/audit/dot

The bench prepares real, healthy grouped and legacy journal fixtures once under scratch, compares all invariants to the pinned parser and original full-file SHA, and does not stage or modify source on any non-audit branch. All signed API operations use loopback disposable stores and fixture credentials. Main and followup results use five alternating repeats for each ordinary baseline and arm, with measurements around candidate operation only. Signed catalog tests compare whole output including empty lists; live append tests verify ordinary valid byte prefixes, not vulnerability reproduction. See paired tab-separated summaries and exact logs.

Only the exact selected stack combines all ready changes. Independent patch files share native source context but are not a guarantee of stacking independently. The reproducibility check applies and reverses every preserved patch; then it compares reconstructed selected source with the qualified engine. The entire root suite and production WAN were not run.
