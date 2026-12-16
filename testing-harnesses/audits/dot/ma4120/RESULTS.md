# MA4120: operation density is not yet a useful deferral default

Four exact source pairs from immutable official x86-64 releases.
No executable was loaded or run. All paths reconstructed byte-identical
compressed program, references, copy geometry and decoded bytes in
ordinary/race. Five rotated ordinary rounds; arm 1 is always defer,
arm 2 the 8,192 ops/MiB guard, arm 3 the 32,768 ops/MiB guard.

| Fixture section | Stock / always median allocated MB | Always elapsed wins | 8,192 activated? |
|---|---:|---:|---|
| ripgrep .text | 177.61 / 167.13 | 4/5 | yes |
| jq .text | 56.86 / 51.70 | 2/5 | yes |
| ripgrep .rodata | 6.36 / 6.04 | 4/5 | no |
| jq .rodata | 7.52 / 6.16 | 3/5 | no |

32,768 did not activate in any fixture. 8,192 admits both actual .text
pairs, not both .rodata pairs. The admitted jq .text control still
lost 3/5 elapsed comparisons with either active arm. Inactive arms
can show apparent changes (e.g. jq .rodata allocation variance);
do not attribute them to deferral. This shows a real allocation
opportunity beyond synthetic relocation, not a robust executable
or general speed gate. Keep deferral off the default and separate
from the independently qualified MA4092 framing/lanes sizing patch.
