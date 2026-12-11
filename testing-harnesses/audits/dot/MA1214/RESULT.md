# MA1214: projection removes all blocked-span planner allocations

**Advance signed allocation qualification, not a latency claim.**
The local planner only needs the first block's starting offset and
last block's ending offset, so it can project those during the exact
validation walk rather than keeping offset/length/digest arrays.
The actual decoder still retains and uses verified digest rows.

Seven alternating pairs per codec, 61,440 exact projected intervals
per arm on 80 actual native pack records each. DEFLATE elapsed
process CPU paired median was 0.682× and cumulative allocation
12.27 MB → 0; LZRC was 0.762× and 4.18 MB → 0. All seven CPU pairs
improved in both codecs. Thirty-two signed 4 KiB responses
after actual loopback offload were exact using the projected planner.
This measures the kernel only; quantify its share of end-to-end signed
work before selecting or stacking it.
