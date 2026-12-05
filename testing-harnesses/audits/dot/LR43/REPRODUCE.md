# LR43 reproduction

Use Linux with the matching Go 1.27 toolchain, a local Git checkout containing
DF39 and a writable copy of this audit directory. The engine source and the
two deterministic executable fixtures are checked by SHA-256. The MA69
fixture recipe generates the linked sample; gofmt is a holdout from that
toolchain. The ZIP and gzip inputs are deterministic in test code, not
committed binaries. Never execute generated fixture binaries.

    bash code/reproduce.sh /path/to/zeros3 Native
    bash code/reproduce.sh /path/to/zeros3 Costs
    bash code/reproduce.sh /path/to/zeros3 Pressure
    bash code/reproduce.sh /path/to/zeros3 Race
    bash code/reproduce.sh /path/to/zeros3 Bench
    bash code/reproduce.sh /path/to/zeros3 Root
    python3 code/summarize.py raw

The native model uses the authenticated canonical record and the archive's
real range method. Each byte slice is compared to the original archive; setup
also verifies the full reconstruction digest. A paper result is not imported
as an engine claim. Logical ReadAt bytes/calls are **not** physical I/O;
warm local sum-of-read measurements are not p95 or remote measurements.
The narrow concurrency test controls the first body ReadAt to give a known
join opportunity. Shared model execution uses Go's race detector.

Patch files are research deltas, not applied engine source. Stock-clip includes
earlier exact reader geometry from MA67 and MA69 as a control. Isolated
*-after-clip patches take stock-clip as input; raw fit.patch takes DF39.
Any numbers about cache policy must hold the decoder patch set fixed.
