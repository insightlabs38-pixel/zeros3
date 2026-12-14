# LR811 — Ext4 confirms exact suffix bytes, not a format win

Repeated LR810 on an explicitly verified ext4 workspace root,
not Go's tmpfs. Both the default-sized native pack corpus and
synced suffix models lived on ext4. All 1,114,112 native locator
rows—including their original full digest and row CRC—were
reconstructed byte-for-byte.

Real allocated locator blocks fell from 66,158,592 to 61,767,680
bytes (6.6% smaller), the same effect as the provisional tmpfs
model. Including the unchanged packs, it was 226,590,720 to
222,199,808 bytes (1.9% smaller). Warm mapped point CPU was 1.153×
stock for the 1,048,576-row run (only one of seven pairs faster)
and 1.039× for the 65,536-row run. Hold the new on-disk format
despite real disk savings; larger payloads dilute them further.
