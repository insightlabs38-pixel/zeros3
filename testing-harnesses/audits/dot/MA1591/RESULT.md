# MA1591: optional padded scratch sized to actual records

Compare incumbent combined inflater state, MA1588 split with fixed
padding, and split with one growable pooled padding buffer. Input
and output spans are disjoint; copy, padding, grammar checks and
decoder byte accounting are unchanged. Two release sources, six
interleaved rounds and four size mixes. 94,464 exact valid decodes
with and without dictionaries; warm median allocation zero.

| Lane | Stock cold B | Fixed split cold B | Growable split cold B |
|---|---:|---:|---:|
| Tiny (121 B–2 KiB) | 33,032 | 32,536 | 23,024 |
| Wide-small (up to 8 KiB) | 33,032 | 32,536 | 38,512 |
| Large only | 33,032 | 13,832 | 13,832 |
| Mixed | 33,032 | 32,536 | 29,872 |

Both corpora give the same cold medians. The reallocation ladder
makes wide-small batches cost more than the incumbent even though
the final retained capacity might be smaller. Tiny warm CPU is
about 5–6% higher with the growable arm. Do not use growable pads as
the general default. The isolated large-only fixed split result
does not automatically imply a whole-request allocation win.
