# MA3120 · Cross-minor CMake history-page compression control

Official CMake 4.2.3, 4.3.5 and 4.3.6 produced 190 retained
versions across 1,800 deterministic source paths, versus one
archive in the earlier adjacent holdout. All six layouts and
3,072 sampled point decodes reproduced the original checked pages.

Single-page DEFLATE freed one 4 KiB physical block: 24,576→20,480 B
in the shadow history container. With warm OS file pages and no
decoded-page reuse between these sampled points, the raw controls
took 8.6–8.7 µs per read/check versus 97–104 µs with compression.
There was no extra physical gain from grouping both pages, but it
almost doubled the data expanded per point. Group timing was noisy.

Hold any format/default change. The storage saving is small in
absolute terms and this fixture would make a decoded-page miss
substantially more expensive. These are shadow-container and warm
read/check measurements, not latency on a physical cold device.
