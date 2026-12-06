# Reproduce MA184
Go 1.27. Apply patches/selected.patch to MA183 SHA-256 1c255adc5b7d98f1a2290678d95ac9ff77aefb68b24d231d2507ff4bcbc5fe99 or run code/gen.py BASE | gofmt. Result SHA-256 29e2aeec3e830c4dbb4bee23c9a28479d935baa651644ba8235188dfc19c73bf.

Include original root tests and testdata for both signed panels. On both binaries use code/panel_test.go, GOGC=73, LR119_CORPUS pointing to verified LR118 inputs, and TMPDIR on ext4. Pin P2/P4 and alternate binary order. Run TestMA184OnlyLeasesWhenNeededAndNeverExceedsCap along with affected native tests (see raw/native.log) and targeted -race checks; use MA182 abort fixtures for error-path coverage.
