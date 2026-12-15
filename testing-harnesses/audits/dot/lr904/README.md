# LR904: Independent OpenWrt raw and distribution controls

Official OpenWrt 25.12.6 EFI ext4 and SquashFS gzip release
files passed the publisher checksums. The entire decoded raw
files are both 126,123,520 bytes. Exact replay uses the actual
signed ingest pipeline; the byte-for-byte signed GET, ETag and
every chunk digest matched stock (48 ordinary and 16 race). Inputs are data, never booted.

Three warm ordinary paired rounds, median timed signed PUT (ms):

| Input | Stock | 2/8 | 4/8 | Stock repeat |
|---|---:|---:|---:|---:|
| ext4 raw | 318.72 | 196.96 | 206.16 | 237.07 |
| ext4 gzip | 25.00 | 23.05 | 25.25 | 24.55 |
| SquashFS raw | 221.72 | 187.11 | 193.95 | 231.04 |
| SquashFS gzip | 22.64 | 23.66 | 25.56 | 23.17 |

Raw ext4 at 2/8 beat both stock controls in all three rounds.
Raw SquashFS had a large slow round in each candidate and
compressed controls were mixed. This supports a raw-padded
case beyond OpenBSD, not a default transport rule. [LR907](../lr907/PLAN.md)
now compares first ingestion into a fresh store. No layout or
chunk boundary changes.

[Publisher](https://downloads.openwrt.org/releases/25.12.6/targets/x86/64/) · [Hashes](raw/input-receipt.jsonl) · [Normal](raw/focus.log) · [Race](raw/race.log)
