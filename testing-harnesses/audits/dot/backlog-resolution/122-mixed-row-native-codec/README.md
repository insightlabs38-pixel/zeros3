# DF139-I2: mixed-field records, exact native pack qualification
Unmodified DF139 owner 8c8941471b643db3f833a6246fb3f0795041c396, engine blob 93e4d6b121baf1c85a95bea369802a5ec3e09c7c. Experiment with the new native codec11; no new format or production parser.

Actual PDAL/data at ce0024257c573526389c4db9ab26e82739b8aaa9 includes two independent genuine LAZ LiDAR point sets, Autzen (10.65M points, 34-byte mixed records) and libLAS test (3.60M points, 28-byte mixed records). Both Git LFS payloads verified against their pinned SHA-256. Decode with laspy 2.6.1/lazrs 0.7.0; first/last 120k original rows each. The libLAS archive has no readable random-seek chunk table, so sequential decode produces the final sample. A small independent 1,065-row color fixture is a control; two tiny fixtures are retained but below experiment size floor; a byte-identical duplicate is not counted. Exact decoded structured point bytes, not byte-exact reconstruction of the original LAZ file.

Compare ordinary 64KiB native static/numeric records, row-aligned byte-plane reorder within one native record, fields as separate native records using producer schema, and schema-free stride+field inference (byte equality and sampled DEFLATE DP). Charge actual verified native pack and serialized ordered layout/reconstruction recipe with block and whole SHA, component digests and record overhead. Structured block size is nearest row-aligned block below 64 KiB, so geometry differs slightly. Verify exact entire decoded values and 32 native selected-range queries per arm.

| Corpus | Raw pack+recipe | Byte planes | Declared fields | Inferred fields |
|---|---:|---:|---:|---:|
| Autzen dev | 1,612,280 | 1,181,277 | 1,001,523 | 1,381,112 |
| Autzen hold | 1,526,954 | 1,128,537 | 950,381 | 1,252,829 |
| libLAS dev | 1,445,603 | 934,965 | 687,174 | 841,852 |
| libLAS hold | 1,391,426 | 948,252 | 757,356 | 1,159,162 |
| color control | 18,344 | 19,036 | 19,424 | 20,179 |

Strong declared-field result: 37.8% and 45.6% held-out savings, with fetched encoded bytes per fixed range trace down 42% and 48%, respectively. The naive inferred stride is correct in every non-tiny sample; field widths are inconsistent and inferred cost sometimes worse than simple planes. Small control loses on all transforms, so automatic selection requires sufficient geometry and benefit.

Resolution: promising decoded mixed-record representation; hold native adoption pending better native-codec-aware schema inference, automatic fallback and container/lifecycle qualification. Field-wise native codec physically saves substantial storage on actual data, not synthetic entropy proxies, and exact range reconstruction already demonstrated. The additional representation is not required for ordinary homogeneous arrays (unit120). No production change, no cumulative work. Reproduce extraction from pinned sources in raw/acquisition.txt and run TestBacklogRows122 with fixture root.
