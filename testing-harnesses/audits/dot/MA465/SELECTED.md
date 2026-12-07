# MA465: select only uncompressed page assembly

The one-allocation assembly route applies only to uncompressed Parquet pages. It checks the captured compressed payload length and appends header, levels and unchanged values directly. Compressed V1 and V2 retain their prior finish paths. No codec, stored format or component changes.

Two actual uncompressed producer files allocated 13.0% and 13.9% fewer bytes end to end: 1,373,776→1,194,656 and 500,584→430,952 B. [The fixed-work CPU control](../MA470/FIXED_CPU.md) did not establish a speedup on either. The broader V2 fusion and the separate compressed V1 staging patch were not selected.

The exact selected chain through MA466 plus raw-only patch gives SHA-256 4933718c3f6f808dfe9ee8b515bc6a6aca34ab7debba6897d42fed76c483d131. The focused forward test covers 360 retained native producer pages across 11 fixtures with 360 exact individual pages, 22 exact whole outputs and 720 exact seam reads across one and four workers. This extends the original 216-page panel with four held-out fixtures. The original parallel Brotli/LZ4 test is an unchanged-path control. Targeted race, vet and a standalone single-file build passed; see raw/forward/. The added test helper supersedes the seven-fixture copy for this forward run and uses the previously recorded MA466 held-out fixture preparation.
