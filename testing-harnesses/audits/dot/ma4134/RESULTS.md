# MA4134: explicit recode realizes the Pythia compression estimate

The [MA4130](../ma4130/RESULTS.md) digest trace cleared the obsolete
CDC records and found genuinely new raw model payloads. On the same
native cohort, PriceCurrentStorage rejects the two choices rather
than charging incomplete compaction as a present saving. Archive
and mixed default quoting both choose them. Verify component payload
bytes independently with packPriceLen and then run explicit repack
using compression, Recompress and KeepUnchanged.

| Physical state | Ext4 allocated | Model payload excl. framing |
|---|---:|---:|
| CDC / price-current control | 1,445,888 B | none |
| Chosen representation after ordinary harness reclaim | 2,076,672 B | 1,575,067 B raw |
| Chosen representation after explicit recode | 1,241,088 B | 744,110 B |

packPriceLen quoted 744,110 B for the same 18 canonical payloads,
exactly what the native recode stores. Complete repacked files occupy
1,227,278 logical bytes, versus the optimizer's planned 1,227,251
byte figure; this near alignment is specific to this small fixture.
The physical result switches from +43.6% to -14.2% versus CDC.

Realizing the estimate required rewriting three packs, writing
1,227,278 pack bytes and reading 2,362,937 logical source bytes.
The CDC and price-current lanes kept their existing packs unchanged
after the no-gain preflight. These are engine work counters, not SSD
write amplification. Exact current signed and verified historical
bytes passed ordinary/race, with identical recode/quote rows.
[MA4152](../ma4152/PLAN.md) compares the existing CLI-benefit
selective recode with using the same compressor at representation
publication; do not change global PUT compression or defaults.
