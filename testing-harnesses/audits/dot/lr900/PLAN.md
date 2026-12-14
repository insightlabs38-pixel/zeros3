# LR900: Skip repeated-byte Gear rolls, not existing boundaries

[ZERO](https://cs.uwaterloo.ca/~alkiswan/papers/ZERO_BigData26.pdf),
§§IV–VI, measures repeated-byte regions and extracts them with new
reconstruction metadata. [WideCDC](https://www.usenix.org/system/files/conference/fast27/fast27spring_prepub-udayashankar.pdf),
§4, uses a cheap gate before wider comparisons but changes boundary
selection. [Benchmarking CDC Algorithms](https://arxiv.org/pdf/2610.13704),
§III, separates cut rules from search mechanics and calibrates sizes.
Do not import a new boundary algorithm or representation.

For repeated byte b with a=Gear[b], the fixed point is z=-a mod 2^64.
After k repetitions the exact full state is z+((h-z)<<k). Low 16
bits reach the fixed point after 16 identical bytes. Roll the first
16 bytes normally; if no cut was found, each proven same-byte run
thereafter cannot cut under a 16-bit mask. Jump its state exactly,
even when a streaming caller will later continue from the returned
hash. Process every byte in the gate and all unmatched tails.

Compare a single prefix gate and periodic 1 KiB gating with
duplicate stock controls; never search less carefully. Check exact
offset AND full hash for all byte values, randomized initial state,
short runs and masks, then actual streaming cuts under read-size
variation. Report scan time separately from any storage or ingest
claim. Release tar and Go compiler are holdouts; SQLite zero blobs,
random and repeated/mixed sequences are labeled controls.
