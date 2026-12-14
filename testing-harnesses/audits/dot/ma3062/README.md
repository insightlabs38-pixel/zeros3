# MA3062 · DF94 fast native lane: inventory passed, setup gaps remain

Ran the original fast selection (2,290 of 2,612) against exact DF94
production plus only the MA3055 test patch. The fixed inventory test
passed on its first attempt. Result: 1,987 pass, 293 skip, 10 fail.
All ten failures traced to the staged checkout: seven failed historical
`git show` lookups and three absent vector files. No clean full-lane
pass claimed. This did not run the validator's format, vet or map steps.

MA3066 restores the exact vector files and genuine historical
binaries, then reruns only those ten plus the inventory test.
The initial run evidence stays separate to avoid overstating it.
