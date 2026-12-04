# Reproduce MA29

Use Go 1.27.0, Linux amd64 and Python 3. Start with the unmodified zeros3.go and go.mod from DF33 0905867a182544959692acbef8fc6bce9179aab8 in new scratch; copy this unit's code/ files there. Keep a separate clean native root test tree at the same SHA. Export GO as a path or a command, and choose a disposable GOCACHE. No external or production store is used.

    sha256sum zeros3.go
    bash run-lab.sh
    bash run-root.sh
    bash run-native.sh /path/to/DF33-root-tests
    bash qualify.sh /path/to/DF33-root-tests
    bash confirm.sh
    python3 summarize.py

The summary script consumes individual files emitted by the runners; the checked-in raw logs concatenate them with filename markers, shedding trailing vendor whitespace. Use a fresh isolated filesystem/cache control when measuring physical cold I/O. The serial cold-root arm clears only the parsed cache; the other Store arms are warm and each concurrent result is compared byte-for-byte. SQLite/CAR supply native 4 KiB and whole arms; Merkle/TAR supply whole arms. A discarded preflight tried unsupported direct Merkle/TAR ranges and recorded the missing native reader; those operations were not claimed as passing benchmarks.

Signatures, lengths, SHA checks, capabilities and root UUID order are preserved. The new internal FIFO test is a normal durable-root lifecycle model in memory; it deliberately fails on stock and passes on final. Final evaluates all real index rows. Native evidence does not justify shifting persisted bytes or weakening any protected or durability check.

Standalone candidate: apply patches/final.patch to the exact pinned source in a fresh scratch copy and build zeros3.go. Do not apply the other named patches cumulatively: they are same-base alternatives or attribution controls. The setup applies no changes to research/next, main or Duet.

Optional cumulative: use the MA28 + LR18-patched native tree and matching fixed fixture directories prepared by LR18. Invoke cumulative.sh with that tree, the stock catalog/wide bundle directory, and the LR18 native writer bundle directory, respectively. Compare its four LR18WIRE lines with LR18's final focused receipt.
