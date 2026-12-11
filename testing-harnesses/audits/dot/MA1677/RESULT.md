# MA1677 | Price the actual listing portfolio across packed codecs

Pinned stock DF77/78 vs. strict packed read scratch, scratch plus plain first-page reservation (MA1675 model), and those plus split legacy decode value (MA1680 candidate). Native packed assets: compact/raw (420), legacy/raw (419 plus a separate large manifest), and legacy with stock explicit recompression (419 compressed plus the same kind of fallback). All 1,512 exact signed responses matched within their stores.

| Fixture | Allocated B/request: stock / scratch / bundle / bundle + separate decode |
|---|---:|
| Compact, raw packs | 582,443 / 420,910 / 399,046 / 311,648 |
| Legacy, raw packs | 1,348,154 / 791,147 / 769,444 / 769,572 |
| Legacy, compressed packs | 1,388,830 / 1,357,472 / 1,331,739 / 1,338,230 |

Relative to stock, the last arm reduced allocated bytes about 46% on compact/raw and 43% on legacy/raw, but about 4% on legacy compressed packs. Compact allocations fell by 849 per request, and warm fixture median wall was 0.86 → 0.76 ms. The binary heap split did not help the legacy decoder (as expected). The compressed lane still allocates decoded output and is a separate opportunity (MA1679), not a reason to extrapolate raw-pack savings.
