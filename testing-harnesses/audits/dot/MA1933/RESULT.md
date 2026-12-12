# MA1933: Narrower posting prefixes save directory memory but can cost probe work

Existing verified 12- and 16-bit layouts encode the identical 262,144
ordered postings. Every lookup matched between legal formats for an
authentic-sketch, uniform and concentrated cohort, both retaining
and discarding the decoded directory. This is a layout screen, not a
new writer policy or hashed format. Four rotated pairs per condition.

| Retained-directory condition | 12-bit vs 16-bit ReaderAt bytes per 2,048 probes | CPU ms, 12 vs 16 |
|---|---:|---:|
| Uniform | 1,442,089 / 83,330 | 2.11 / 1.67 |
| Derived native sketches | 598,466 / 733,380 | 6.18 / 3.47 |
| Clustered control | 765,952 / 614,140 | 10.24 / 9.61 |

The decoded directory is 16,388 vs 262,148 bytes, with file size
2,900,000 vs 2,883,612 bytes. On the actual sketch trace, the narrower
setting sometimes returned fewer bytes but did 21,299 vs 9,312
ReaderAt calls; byte count alone would select the wrong CPU tradeoff.
The no-directory control gave the same direction (5.87 vs 3.81 ms).
Retain the wire geometry policy; test compressed runtime directories
as a separate choice. ReaderAt returned bytes are not device traffic.
