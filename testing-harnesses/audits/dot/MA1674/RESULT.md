# MA1674 | Qualified private packed-record scratch for LIST timestamps

DF77/78 pin: `6f3505b4ce112793e6ea6245bd2485b0f8933416`; source blob `4eda202b6796f965c3d532772ecff10648ae3a61`.

The signed LIST handler owns the optional scratch. It is used only in its synchronous timestamp extraction and only for reads of records up to 64 KiB; raw bytes are consumed before the next read. The complete packed record, header, layout, hash and timestamp checks still run. Larger records, other callers, cache hits, legacy JSON decoding and separate-file fallback retain their usual behavior.

Native default/legacy proof: independent manifest timestamp comparisons; 146 signed exact responses per focused/race trial, including six concurrent clients mixing exact GET and LIST. Stock incumbent/error/pagination and DF77 suffix tests are unchanged. 15 focused and 14 race tests, plus both Linux arches. Producer seal refreshed and checksum table unchanged; zero-fuzz patch reproduces the compiled source.

The [MA1673](../MA1673/RESULT.md) holdout observed 28–41% lower cumulative allocation with wide, packed-rich manifests. This standalone has no absolute Go slice-cap guarantee; the separately tested combined variant adds an explicit 64 KiB cap.
