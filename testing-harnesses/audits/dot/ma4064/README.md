# MA4064: qualified signed ZN7 range bundle

Fresh pristine DF110/111 producer stamp. Exact signed whole and
range bytes, 256 KiB piece carry only for split reads, request
isolation, bounded two-family cache inputs, independent concurrent
requests, short EOF/tail, wrong destination length. Ordinary owner
and producer identity checks, race signed scope, both Linux builds,
and byte-exact forward/inverse patch application passed.

[MA4050](../ma4050/RESULTS.md) measures 23.14→16.21 MB allocated on
the wide signed case and 12.03→8.88 MB at 1 MiB. The bundle is not
claimed to beat the carry-only arm's timing. [Carry alone](../ma4032)
and [copy removal alone](../ma4030) remain independent alternatives.
