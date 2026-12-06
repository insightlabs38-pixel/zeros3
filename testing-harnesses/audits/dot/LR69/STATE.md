# LR69 active checkpoint

Six complete paper sources. Eleven official CLR releases restored byte-exact under native trace instrumentation: 277 physical directories and 1,545,066 ordered calls. Capture includes real semantic alias identity and class-index construction time; that time excludes some caller preparation and is not an isolated hardware benchmark.

For Roslyn 4.14, current modeled cache peak is 23,087,493 B. Future-known phase release reduced that to 14,590,486 B (37% less) and exact last call to 8,567,143 B (63% less), both without rebuilds. Across all eleven DLLs, the phase oracle used 58–63% and last-call 36–45% of baseline peak. Blanket clearing at phases rebuilt 25–29 directories and tripled-ish construction time; an 8 MiB nonuniform-cache trace has a materially different price by heuristic. Next: build a practical static phase plan and price actual native lifetime and codec outcome. Current wire unchanged.
