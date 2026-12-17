# MA4656: three independent inventory path/format controls

Normal and race checks preserve canonical inventory SHA and byte
length, each parsed record, path grammar, component ordering, and
writer call/short-write/error behavior.

| Isolated ordinary scope | Stock | Trial |
|---|---:|---:|
| Format 65,544 lines, allocation | 7.31 MB | 5.1 KB |
| Validate 131,072 public Go-distribution paths, allocation | 10.72 MB | 0 observed |
| Sort-order check 65,520 adjacent source paths, elapsed | 4.40 ms | 1.55 ms |
| Sort-order check 4,092 very long common prefixes, elapsed | 25.72 ms | 9.07 ms |

Values are medians of four interleaved runs. The formatter uses
one reusable line, the validation scan does not split components,
and the comparator preserves component order, including slash vs
punctuation. These are isolated CPU/allocation results and not
whole capture or I/O timing. [MA4670](../ma4670/PLAN.md) stages the
one-stamp signed integration, excluding all backup format changes.
