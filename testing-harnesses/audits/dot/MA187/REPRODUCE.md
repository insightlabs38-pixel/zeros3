# Reproduce MA187
Go 1.27. Apply patches/selected.patch to MA186 SHA-256 07bd10a14bc9f2b5bc24af76f3bdd672a10a56d3963b7e16c7c5a166b1fc77c5, or run code/gen.py BASE | gofmt. Result SHA-256 cc7f7fb3c80591f436d33c6ee750ea7033bc3eaa911d6ae00de4de2ca9470c7f.

Run native guards with the original tests, testdata, and code/guard_test.go. For same-process timing, generate a test-only engine from selected via code/pairgen.py and add code/paired_test.go to the original native suite. Mode 0 native prior, 1 logically charged repeats, 2 selected single-chunk charge. Set TMPDIR on ext4, pin P4, and use LR124's verified sparse blob and LR118 corpus via LR124_SPARSE and LR119_CORPUS. Run TestMA187SignedPaired twice. Run native close, range, remaining-copy fallback, and repeat guards with -race on selected.
