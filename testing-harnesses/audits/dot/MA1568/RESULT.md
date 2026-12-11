# MA1568: independent decoder holdout holds the experiments

Preselected median-sized qualifying source/docs members from Git
and FFmpeg release archives, two preset controls and a real Go ELF
.text slice. Compare stock, branch-free direct distance bits
(MA1566), overlap doubling (MA1567), and both. All 28 variant
outputs and final adaptive model states are exact.

FFmpeg source is slower in all three paired trials under all
three alternatives (medians +9%, +7%, +6%). One FFmpeg
documentation preset is favorable (−12% direct and −14%
doubling median), but the ordinary documentation and Git controls
are mixed. The largest natural overlap here is only 449 bytes
in a 64 KiB ELF slice. Keep the default decoder; a faster
synthetic repeat loop does not generalize to the holdouts.
