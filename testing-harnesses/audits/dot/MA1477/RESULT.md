# MA1477: bounded per-dictionary channels retain more after GC

Try one or two prefix-preserving idle windows per dictionary, with an eight-window shared spill. All actual LZRC replays recovered exact original bytes. Three cases use 16, 128 and 240 KiB dictionaries. The bound limits available slots but the channels hold their buffers strongly, unlike the original GC-sensitive sync.Pool.

After a forced GC, the one-window arm increased median retained heap in every panel: **0.33→0.74 MB**, **2.76→4.92 MB**, **2.18→2.80 MB**. It allocated less while active in larger panels and sometimes ran faster, but fails the intended retained-heap improvement. The two-window arm retained still more. No per-dictionary channel default. Test a single bounded pool with reusable dictionary tags, so slots do not grow with the number of referenced contexts.
