# DF164: remote reads that plan what a rebuilt body depends on

Contributor to DF167. Pin research/next 0ab0dc7f (DF160-DF163, engine 24ce0cc2). Engine: zeros3.go e02f6312. MB = 10^6 bytes.
Host: 4 vCPU, 15 GiB, Go 1.27.5. "Round trips" is the longest chain of GETs that each began after the one before had ended.

## Cost map (what DF23, 80, 98, 118 left)
- A chunk list, and so a volume, a tree or a composed object, knows its chunks: one range is one round trip. Nothing to gain there.
- **A body rebuilt from others is not planned at all.** A delta, its bases and a structured representation read their dependencies one piece per GET, at most four at a
  time, and each COPY interval follows the chain down by itself. At 20 ms a 4 KiB read of a delta took 3 round trips, of a nested history up to 22 (475 ms).
- A bundle export knows all its chunks, in digest order, and fetched one per worker: 1564 chunks of a 38 MB store took 1004 GETs and 20 s at 80 ms.
- Gaps were bridged up to a quarter of the bandwidth-delay product (625 kB at 1 Gbit/s, 20 ms) even with free slots: 5.3 MB fetched for 0.9 MB of scattered base pieces.

## What was built (section 13g "planned dependencies"; hooks in 16e, 16b)
1. **Steps are planned whole** (`remotePlanner`, `remoteWant`): headers of all envelopes of the closure at open (records are local), programs of the frames a read covers,
   then every base piece or block range they name. A plan only starts page-cache fills. Readers fetch, wait and verify by digest as before, so proofs, fallbacks and errors are unchanged.
2. **Short reads run level by level** (DF127's window executor) where they may fetch. A content whose last four reads missed no page is read the direct way (`remoteWarm`).
3. **Whole reads plan their closure ahead** by relative position in each body (`closurePlan`), in a window of at most a third of the page cache. Bases over twice the target's size are left out.
4. **Gaps are priced by free slots** (`coalesce`): up to 64 KiB always; wider only while requests outnumber slots, narrowest first, never above bandwidth-delay product / slots.
5. **Plans are given up with their reader** (`remoteGroup`): fills nobody else waits for, with 256 KiB or more to go. A reader that loses the race fetches the page itself.
6. Decoders that read an offloaded base in 256 KiB steps get windows that grow to 1 MiB, charged to the budget all long reads share.
7. **Bundle exports** (snapshots, deltas, volumes, trees) plan their chunks in windows of 16 MiB, at most a third of the page cache.

No format, feature, flag or dependency. A store with nothing offloaded has no planner. Control: `remotePlanned = false`.

## Results (held out: code/HOLDOUT.md, written first; two rounds, every byte compared; raw/holdout.md has all rows, 2 ms too)
Reads and load were measured on engine a3cf2a2b (commit 3a0f4847); the final one differs from it only in bundle exports (7).
Means, pin -> new; the A/A copy is within 3% in time. `auth`: the serving optimizer's default; `strong`: nested, depth 4.

| store, read | 20 ms, 1 Gbit/s: ms | round trips | GETs | KB | 80 ms, 100 Mbit/s: ms |
|---|---|---|---|---|---|
| auth, 4 KiB | 56 -> 47 | 2.6 -> 2.1 | 2.8 -> 2.2 | 121 -> 94 | 224 -> 183 |
| auth, 1 MiB | 103 -> 62 | 4.6 -> 2.5 | 11.7 -> 4.3 | 1533 -> 825 | 475 -> 285 |
| auth, whole | **175 -> 69** | 6.9 -> 1.6 | 20.2 -> 4.0 | 4878 -> 3024 | 863 -> 412 |
| strong, 4 KiB | 84 -> 62 | 3.8 -> 2.7 | 4.5 -> 3.5 | 291 -> 222 | 329 -> 244 |
| strong, 1 MiB | 171 -> 120 | 6.3 -> 3.7 | 15.1 -> 7.3 | 2192 -> 1318 | 677 -> 453 |
| strong, whole | **289 -> 124** | 9.3 -> 1.8 | 24.2 -> 5.3 | 4198 -> 3087 | 1116 -> 474 |
| chunk list, whole | 62 -> 63 | 1.8 -> 2.0 | 4.6 -> 5.4 | 2180 -> 2025 | 335 -> 336 |

- **Bundle export** of the three stores (raw/export.md, added after the hold-out plan): 5.0 -> 1.0, 3.2 -> 1.1, 4.7 -> 3.4 s at 20 ms; 20.1 -> 4.9, 12.5 -> 5.1, 12.0 -> 6.3 s at 80 ms; 57-76% fewer GETs,
  bytes +0-4%, the same bundles bit for bit.
- **Load** (4 clients, one trace, caches filling, 3 rounds, raw/load.md): `auth` 1.42 -> 0.60 s and 322 -> 132 GETs at 20 ms, 4 KiB p99 85 -> 63 ms; `strong` at 80 ms 6.2 -> 4.2 s, p99 553 -> 427. Bytes +-2%.
- **Price** (modeled from counted GETs and bytes at illustrative list prices, raw/fees.md): `auth` and `strong` reads cost 16-80% less under all three tariffs. Chunk lists: -7 to +18%.
- **Memory, CPU:** peak RSS under load within 5%, CPU equal or lower. With page caches of 8 and 1 MiB (dev set) never slower on average than the pin (raw/small-cache.md).
- **Local packs:** unchanged (26.2 -> 24.8 and 34.2 -> 35.1 us, six runs, ranges overlap; raw/warm.txt). **Warm pages:** 4 KiB at new places 22-43 us at the pin, within its spread now; always going by level cost 43-99 us and was rejected.

**Expectations.** Met: 1, 4, and 2 and 5 for `auth` and `strong`. **Not met, or worse:**
- 64 KiB reads of `strong` take 8% more bytes at 2 ms (339 -> 365 KB): small envelopes are read whole.
- First byte of a whole `auth` read at 2 ms: 10 -> 14 ms, though the read ends sooner (59 -> 39 ms).
- `cdc` under load at 80 ms was 8% slower in the first three rounds in both copies. Ten fresh paired seeds: +1.3% wall, slower in 8 of 10, tails equal (raw/load-cdc-pairs.txt). Neither gaps nor dropping explains it.

## Proof
- zeros3_df164_test.go, 10 tests: exact ranges with and without plans and at four cache sizes, damaged answers, readers that leave beside readers that stay, dropping and its lost race,
  coalescing (table and property), run windows, bundles, plan windows, bounds returned, no planner in local stores. 13 planted defects, all caught, one only after a test was added (raw/defects.txt).
- raw/tests.txt: 67 selected tests normal and retire-all, race on the new ones. **`TestDF80Readahead/random` fails in normal mode, on the pin too**, every time: its fixed random offsets
  happen to form a run of three. The gates run it in retire-all only, where it passes. Not changed here.

## Limits
- One host, in-process origin on loopback; the link is a sleep and a shared token clock, one HTTP/1.1 connection per GET in flight. No real provider, TLS or loss.
- Data dependencies stay: a chain of n deltas needs at least n+2 round trips when its programs are not small. Bases read twice the target's size or more are not guessed.
- Not measured or changed: chunks a sync or `transfer` peer asks for, and proofs of offloaded bodies outside `verify -deep`. "Atlas" is in no branch; P6/E1/F1 were taken from the assignment's words.

## For DF165, DF166 and DF167
- `remotePlanner.start/roll` take `remoteWant`s; anything with a list of chunks can use them. `prefetchAs(key, size, ranges, demand, group)` replaces direct `prefetch` for planned demand.
- **DF165:** pages of a dropped fill fail with `errRemoteDropped`; code that waits on pages must use `remotePage.wait` and retry. New stats: `dropped`, `dropped_pages`.
- Taken: no section number, feature or flag. `repOpenRootReaderIn` has two more arguments. Regenerate `rgProducerSource` and the source map (both current here).

