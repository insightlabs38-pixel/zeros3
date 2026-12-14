# LR810 — Exact suffix layout saves disk space but loses warm point speed

Reconstructed all 1,114,112 canonical locator rows byte-for-byte,
including the full digest and existing row CRC. The mapped lab files
omit only whole bytes implied by the original bucket and fingerprint.
They retain the entire original lookup metadata section and are not
recognized ZeroS3 run files.

| Native run | Implied bytes per row | Stock allocated | Suffix model allocated |
|---:|---:|---:|---:|
| 1,048,576 rows | 4 | 62,263,296 B | 58,068,992 B |
| 65,536 rows | 3 | 3,895,296 B | 3,698,688 B |

Measured allocated blocks on the runtime tmpfs fell 6.6% for the locator files and 1.9%
across packs plus locator files in this tiny-record cohort. Warm
mapped point decode CPU was 1.289× and 1.221× stock on the two
runs; the compared records and CRC results were exact. Do not
[LR811](../lr811/PLAN.md) separately verifies backing ext4; these are not device-backed measurements.
change the format. The storage gain alone does not offset the
lookup penalty, and ordinary larger payloads dilute the store gain.
