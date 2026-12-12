# MA2073: gate the replay key memo on actual overwrites
MA2071 found a last-key memo can help tightly grouped same-key updates
but hurts or does nothing without them. Here test a single replay-local
key memo only after a compact PUT has an archived predecessor. Existing
journal bytes are unchanged. Disable automatic checkpoint fast-open to
exercise actual compact history replay. Two real release histories,
unique keys, grouped bursts and interleaved versions. Six alternating
pairs per lane; present object bytes and archived IDs, timestamps,
digests, sizes, content types and reasons matched stock.

Cold replay median CPU ratios stayed within 0.963–1.022, with no clear
winner. A naïve curl burst allocation median looked much better (0.831),
but opens fell in two memory clusters near 1.00 and 1.54 MB in both arms.
For one pair in the same lower cluster the difference was only 2,864 B,
not 17%. zstd burst and other lanes were effectively flat. Treat the
prototype as a negative for broad integration; MA2075 retests with both
pool generations drained to control cold-start allocation noise.
