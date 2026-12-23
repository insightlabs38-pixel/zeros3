# DF111-I1: derive a DEX canonical delta base from an exact stored raw version

Independent DF135 owner `6a8f18084021014b79f5b379c56c77554baa746e` / engine `09f279f0e8ef237400e423185b922abaf96ff9e2`. The existing managed canonical stream has identity prefixes that improve version delta sizes but can cost extra storage for the first version. An alternative is to keep the real original file, deterministically generate its exact managed canonical stream when it acts as a delta base, and store the stream-domain target delta plus the native target metadata. This separate study measures physical native packs and actual derive-on-read work, not just an assumed ratio.

## Actual release histories

Use the main DEX member extracted without execution from the official public [Fossify Calendar](https://f-droid.org/packages/org.fossify.calendar/), [KISS Launcher](https://f-droid.org/packages/fr.neamar.kiss/), and [Loop Habit Tracker](https://f-droid.org/packages/org.isoron.uhabits/) F-Droid APKs, including eight exact distinct DEX files:  Calendar 23/24/25, KISS 228/229, Loop 20300/20301/20302. Native existing DEX parse/encode uses the exact DF111 canonical component ordering and Cut configuration; native repDXDecodeFrom regenerates each original DEX byte exactly. All APK and DEX SHA-256s preserved, including original unit077 source pins.

Generate native raw and managed-stream XD envelopes with the same matcher, native framing/residual policy and exact native static publication. Compare three physically written, deduplicated native packs with ordered digest recipes:
- raw base and raw delta;
- stored canonical base stream plus its native metadata, canonical target delta and target metadata;
- raw base plus small explicit identity witness (expected canonical stream SHA-256 and length), canonical target delta/metadata. Derive the base again from the actual raw bytes read back from its native pack, and demand exact witness match before applying the stream delta and native DEX decoder.

For base and metadata, use native CDC chunk boundaries; for delta envelopes use ordinary fixed native 32 KiB piece-size partitioning. The experiment does not claim exact production planner frame-alignment, manifest overhead, cross-history reuse or publication policy equivalence. All arms use the same real native static-enabled independent pack builder and verify every physical record plus ordered reconstructed item digest. Each reconstructed target compares exactly to original DEX.

| Release pair | Raw physical pack+recipe | Stored canonical base | Derived canonical base | Derived saving vs raw | Extra derivation CPU |
|---|---:|---:|---:|---:|---:|
| Calendar 23→24 | 3,166,494 | 3,430,569 | 3,050,486 | 3.66% | 455 ms |
| Calendar 24→25 | 2,346,381 | 2,681,289 | 2,284,085 | 2.65% | 450 ms |
| KISS 228→229 | 783,894 | 723,710 | 626,041 | 20.14% | 109 ms |
| Loop 20300→20301 | 3,396,435 | 2,960,017 | 2,607,237 | 23.24% | 605 ms |
| Loop 20301→20302 | 3,120,543 | 2,952,843 | 2,595,570 | 16.82% | 582 ms |

All five actual chronological pairs gain over raw and the stored-stream candidate, retaining original base bytes and actual target whole bytes. The Calendar pair is otherwise a loss with a stored canonical base; the derived representation reverses that outcome. The most changed Loop pair also has a much smaller actual native published canonical delta envelope than a raw delta. This is a strong storage result, but not a universally free transformation: first cold derivation adds 109–605 ms CPU, and repeated readers can pay this again absent a deliberately budgeted exact result lifecycle.

## Disposition

Held new derived-body architecture, rather than immediate format change. The experiment closes the first real storage/CPU evidence gap for this DEX lane. A production design needs a qualified deterministic producer identity/format contract, explicit graph dependency and retirement, a bounded live transform cache tied to the exact raw base identity and verified output, range and concurrent read price, and actual integrated objective and materialization proofs. Keep raw/archival tradeoffs explicit and do not substitute a weaker verification strategy. Test CLR as a separate managed family rather than generalizing DEX.

Reproduce with Go 1.27, actual DEX files pinned in raw receipts and native unit test, set ZEROS3_DEX111_ROOT then run TestBacklogDex111. All five native full proof comparisons PASS. No cumulative work.
