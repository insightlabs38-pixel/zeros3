# MA3600: direct multipart snapshot writing under signed HTTP
Current DF68 already uses a direct XML writer. This removes
the intermediate part/upload row slices and timestamp
strings before it. Retains same schema headers, quote
escaping and one fully built write after checking the page.
Two stock arms, direct-only and direct plus bounded reserve.
560 ordinary and 56 race signed responses were byte-exact.

Median allocated MB per four signed responses:
- 1,000-part page: 5.36–5.39 stock; 4.61 direct; 3.89 reserve.
- Wide uploads: 6.51 stock; 5.92 direct; 4.29 reserve.
- Grouped uploads: 6.48 stock; 5.93 direct; 4.29 reserve.
- Late part page: 1.30–1.32 stock; 1.07 direct; .76 reserve.
Both variants beat both stocks on allocated bytes all five
pairs in those lanes. Reserve reduced measured elapsed
in every wide part/upload/group pair. Tiny upload timing
mixed; loopback fixtures do not imply an internet p95 win.
MA3612 qualifies the clean composition with MA3558.
