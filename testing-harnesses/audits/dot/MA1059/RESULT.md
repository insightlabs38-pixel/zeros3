# MA1059: whole real checkpoint attribution for MA1057

On two full Pythia-14M F16 checkpoint pairs at two restart-window sizes, all 36 native container digests, tensor picks, modes and byte counts, full decoded files, and 288 isolated 4 KiB decode ranges matched. Same runtime verify checks. The official input revisions and SHA pins are inherited from LR403; no weights in this branch.

- Later pair, 65,536-element windows: compiled container **17,713,593 B** in both modes; median encode ~417→324 ms (−22%) and allocation ~410→392 MB. Decode ~218 ms in both. With 16,384-element windows, allocated bytes fell ~6.7% but time was flat.
- Earlier pair mostly selected direct, not residual coding. Allocation change ~0.5%; noisy medians showed small encode movement and mixed decode. No universal checkpoint or end-to-end S3 speed claim.
- Native compiled-code toggle compares the clean MA1057 routines with exact original stock code in the same executable. This is full codec work over in-memory readers, not authority migration time or device throughput.
