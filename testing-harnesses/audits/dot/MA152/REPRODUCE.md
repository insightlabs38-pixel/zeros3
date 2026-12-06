# Reproduction

Base source SHA-256 04d08af02ebf4f717ed990fb7240c1f6e13a5c44f842297822f147bd682646b6 (LR91).
Selected source SHA-256 56266bd7406e1395cdff76cc208225b42bfa52cff4cb2b3865ab5769d5f218f.
In a scratch package apply patches/selected.patch; alternatively run
fuse152.py BASE FUSED and then guard152.py FUSED OUT; gofmt and verify SHA.
The scan152.py BASE OUT lab generator creates the standalone sampler
comparisons. Add native152_test.go and prior private MA149 cache test
adaptations. For the matched stability test add rotate152_test.go and
run TestMA152RotatePlans. Toggle compression and alternate old/new case
order within each shape/repeat; each reports genuine packed planner calls.
Go 1.27.0 linux/amd64, GOMAXPROCS=2, GOGC=73, pinned thread pair.

Held-out codec screen: use the six frozen public Loghub 2k inputs from LR89,
MA152_ENGINE set to the exact selected LR91 base, and MA152_TOOLCHAIN to the
Go 1.27.0 linux/amd64 go binary. TestMA152HeldoutGate uses up to twelve
fixed-position 64 KiB windows per file and adds gzip negatives. Compare
raw/held.log input hashes. The unit of this screen is a record window,
not a full rebalance; heldStats152.py defines useful as ≥1/16 stored-byte
savings and compares prefix versus prefix-or-tail. Do not publish payloads.
