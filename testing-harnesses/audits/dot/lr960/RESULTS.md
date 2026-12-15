# LR960 result: exact independent BF16 exponent windows

Both generated model histories and the uniform control passed
full byte equality and 41 authenticated, scattered 4 KiB reads
per size, all nine ordinary and race cases. At 32 KiB windows,
stored size on first synthetic tensor was 1.639 → 1.393 MB
(-15.0%) including offsets, checksum and class. Scattered
encoded-byte touches were 1.126 → 0.957 MB. The second tensor
matched that pattern. Forced split lost on uniform data at all
three sizes; guarded per-window selection kept stock bytes.
Smaller absolute encoded bytes are not shorter disk latency,
and larger windows still strongly amplify sparse reads.
LR964 reuses the fair per-window charges on pinned public
model tensor slices; no storage-format change is selected.
