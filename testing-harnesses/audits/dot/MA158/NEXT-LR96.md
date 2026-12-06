# LR96: split immutable history without slowing actual reads

Read recent LZ4/LZ77 decoding literature and primary implementations
on separate immutable external histories and overlap copies. MA158's
virtual prototype removed the prefix-window allocation but had mixed
native range timing. Identify where branching and small overlapping
copies eat the gain. Compare exact specialized repeated match copies,
contiguous/dictionary split fast paths, or bounded hybrid workspace
only on unchanged streams and held log/ELF/SQLite/native range data.
Do not gate by fabricated source labels. The selected warm cache
change stays independent. Retain negative results and do not change
the file format.
