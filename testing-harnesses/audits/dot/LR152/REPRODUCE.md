# Reproduce LR152

The model needs only Python's standard library. Six-to-fourteen
steps run on a small finite set; state-space counts are illustrative:
```sh
python3 code/model.py --depth 10
python3 code/model.py --depth 14
```
Copy the .go.txt file as lr152_extent_linux_test.go and run on
the ext4 scratch mount (Go 1.27, two pinned CPUs):
```sh
go test -v -count=1 -run '^TestLR152OpenDescriptorAndRetirement$' lr152_extent_linux_test.go
```
The microtest only creates, unlinks and punches an 8 KiB fixture in
t.TempDir. It does not mount a device, retire operator data, or adapt
the engine. File block counts are filesystem allocations, not NAND.
