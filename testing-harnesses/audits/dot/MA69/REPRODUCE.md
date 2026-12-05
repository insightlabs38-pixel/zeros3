# MA69 reproducibility
Use a writable scratch copy, a local Git checkout containing DF39, Linux and Go 1.27.0 on PATH. Build deterministic local fixtures with Python; do not execute the compiled inputs. gofmt is the selected toolchain's holdout. A C compiler is optional solely for the non-Go AMD64 rejection control.

    bash code/reproduce.sh /path/to/zeros3 native
    MA69_CPUS=2,5 bash code/reproduce.sh /path/to/zeros3 bench
    bash code/reproduce.sh /path/to/zeros3 qualify
    bash code/reproduce.sh /path/to/zeros3 race

The native proof uses the real canonical builder, writer, body resolver and production executable reader; the local meter reports logical ReadAt bytes, not device/HTTP operations. Saved patch files apply without instrumentation. The B9 qualifier copies upstream tests and disables VCS stamping only in the isolated fixture build to prevent unrelated sandbox discovery failures. A fixture build skip does not count as a test pass. The old phase-A restart prototype is superseded by the corrected patch at this directory's root.
