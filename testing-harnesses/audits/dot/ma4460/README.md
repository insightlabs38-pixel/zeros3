# MA4460: lowering the adaptive floor did not reduce transfer
Same verified signed trace, fixed 16 MiB page cache, true adaptive BDP,
gap, and piece logic in both arms. At controlled higher delay, 1 MiB
minimum fetched 120.6–121.5 MB ordinary and 122.2–123.2 MB race vs
114.1–114.4 and 114.5–114.6 MB for 4 MiB. Ordinary elapsed improved
with the lower floor, but race did not reproduce it reliably. Lower-delay
timings mixed. Every signed byte matched. A narrower fixed read-ahead and
a narrower adaptive floor are not the same policy; no default change.
MA4462 separately attributes unique vs repeated accepted response bytes.
