# LR42 reproducibility
Run in scratch with Linux amd64, Go 1.27, Python 3, a writable compiler cache and a clone containing DF39. Only generated stores are used.

    bash code/reproduce.sh /path/to/zeros3 analyze
    bash code/reproduce.sh /path/to/zeros3 native
    bash code/reproduce.sh /path/to/zeros3 shaped
    bash code/reproduce.sh /path/to/zeros3 race
    bash code/reproduce.sh /path/to/zeros3 qualify

The test-only environment ZEROS3_ZIP_SEEK_LAB creates a tagged representation recipe understood only by the prototype. Do not enable it on any production, shared, or user-owned store. The separate stored-DEFLATE decoder patch writes no new format. New tests are not part of the production Go file. Python zlib raw encodes the corpus; record its version and the corpus hashes before rerunning. Runtime network shaping uses sleep over a local canonical body reader, not a real S3 endpoint. Set LR42_CPUS only to CPUs allowed on your environment.
