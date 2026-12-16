# LR1022: challenge fixed Parquet suffix probes against eight byte-exact fixtures

Price inclusive suffix clamping, the required remaining prefix, total
client bytes and serialized requests for 8 B through 512 KiB. Compare
against 8 B suffix then body (two calls, no HEAD) as well as the
traditional HEAD/trailer/body lane. Rebuild the exact footer from the
two authorized extents, with no cache across different objects. Report
analytic wire breakeven, not network timing or ZeroS3 backing traffic.

Sources: [Sirius single-request bind](https://raw.githubusercontent.com/sirius-db/sirius/main/docs/super-sirius/optimizations.md)
motivates eliminating HEAD and its documented 512 KiB default; its actual
fallback need not read only the prefix. [Oasis](https://www.vldb.org/pvldb/vol20/p941-dann.pdf)
targets downstream datapath decoding rather than the signed storage API.
[Modular footer PR #623](https://github.com/apache/parquet-format/pull/623)
is an open draft with independently fetchable layout and statistics;
its PAR3 path is not represented by these cases.
