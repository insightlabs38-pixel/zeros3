# MA1127: calibrate real manifest-root cache pressure on DF67/68

Stock `12935983542a73d42cc53c696f36db25150b46e1` (engine blob `69fe59f69f83f946e624d04e9aa0627115785280`, Go 1.27.0). Published scratch-only 512 KiB Concat objects with production descriptors over 128 stored 4 KiB chunks and used the actual manifest-backed signed range reader. Preserve this deliberately selected loose-manifest route in the holdout; the test is not representative of every default segment or authority path. No synthetic charges were inserted, and no fallback occurred.

| Root objects | Root charge | Root + wrapper charge |
|---:|---:|---:|
| 4 | 110,120 B | 111,912 B |
| 8 | 220,240 B | 223,824 B |
| 12 | 330,360 B | 335,736 B |
| 16 | 440,480 B | 447,648 B |

Each normal and race run checked 80 exact signed 4 KiB responses, admitted every observed root in the isolated calibration, and respected the 4 MiB shared limit. Eight roots are below, and sixteen above, MA1125's 322,488 charged bytes of unused space. This only calibrates the pressure source. MA1128 tests the actual mixed displacement and hit rates of both metadata families under the same cap; no policy, performance or live-heap claim from MA1127 itself.
