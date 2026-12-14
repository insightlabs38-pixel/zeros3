# MA3008 · Hold a uniform reduction in catalog scratch size

A shared 64 KiB+1 buffer saved about 188–197 KB across all
24 paired warm scans compared with the 256 KiB buffer.
The wider legacy lane (8,192 roots) was 1.059× paired CPU
and 1.039× wall, versus A/A 1.012/1.005×, with only two
of six timing wins. Normal legacy CPU was 1.014×. Paged
shared/edited CPU was 0.958/0.989×, respectively, but these
do not remove the wide-legacy cost.

All 72 scan outcomes, 16 signed reachability replies and
30 hash-bound cases matched; real page corruption remained
visible. Hold a global size change. A format-specific size
requires its own mixed-catalog and cross-size test rather
than carrying forward an allocation-only win.
