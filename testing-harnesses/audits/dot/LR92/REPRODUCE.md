# Reproduction

MA152-selected base SHA-256 56266bd7406e1395cdff76cc208225b42bfa52cff4cb2b3865ab5769d5f218f.
Run corpus92.py with the pinned public LR89 logs, Go 1.27.0 linux/amd64
toolchain directory, exact MA152 source and a scratch corpus output path.
Capture stdout as raw/corpus.tsv next to the corpus directory. Repeat
challenge92.py to an independent scratch challenge/corpus path and
capture challenge/raw/corpus.tsv. Source files are local public
distribution inputs; compare per-file/slice hashes, not version labels alone.
The challenge takes only 64 KiB source windows with H0≥7.902, a fixed
number per source and no selection by compressor output.

Generate clone92_test.go from the exact base using clone92.py;
compile with screen92_test.go and the existing Go stdlib-only package/fixtures.
Set LR92_CORPUS to the corpus root; run TestLR92EncodedEvidence and
BenchmarkLR92Decision. Repeat challenge encode four times. Use admit92.py
to generate the small Go admission reporter; run it with corpus and
encoded.log, then stats92.py against both logs. Reassemble raw/encoded-NN
and raw/challenge-J-NN in order for the corresponding encoded.log.
Measured on Go 1.27.0 linux/amd64, pinning two workers. No corpus payloads
or hypothetical production patches are included.
