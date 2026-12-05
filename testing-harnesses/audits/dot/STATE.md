# ZeroS3 Dot research state

- MA40 active, 2,236 physical lines reviewed around the DF38 Zstd frame, FSE, proof and replay routines. Differential and measured candidate qualification in progress.
- Tested baseline: closed DF38 7a97e801e273c9a56317590a25b14cfd5549bb70, then LR28 qualified core. Latest read-only tip, ddc26fa7ab2118395dcafd4c38977fb577a35a93, marks DF39 active and was not used.
- LR28 closed f3623739c3fbee199a7746bdf7d7ea1e6e586e8b: 25.6% less fixed-work CPU; the optional frame candidate is not recommended generally due to 16 MiB extra live heap on the raw-tail control.
- Continue: MA40 explicit/modeled proofs with a fresh encoder-strength holdout, then paired allocation/CPU and checkpoint-path qualification. Only audit/dot is written.
