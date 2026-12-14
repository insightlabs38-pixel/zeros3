# MA3095 · Physical retention of publication units after seal

The normal seal indexes the recovery copies as pack records. The
verified sealed index and authenticated unit scan showed that **all**
dead records in these fixtures were the obsolete copies. Maintenance
already accounts for them. Its ordinary utilization threshold picks
only the smallest-body pack; the larger packs are not missed data.

| Approx. body | ext4 blocks freed in bytes | Live bytes written | Stock selects |
|---|---:|---:|---|
| 256 B | 98,304 | 77,547 | Yes |
| 2 KiB | 98,304 | 335,595 | No |
| 8 KiB | 98,304 | 1,220,331 | No |
| 64 KiB | 98,304 | 9,492,219 | No |

All 576 current/archived payloads and delete states matched after
reopen. Only 24–28 KiB fell in whole blocks made solely of unit
records. That geometric bound doesn't make them eligible for
discard: the current pack digest covers the bytes. Keep the
utilization policy, and do not punch ordinary content-addressed packs.
