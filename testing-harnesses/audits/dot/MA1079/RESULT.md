# MA1079: exact record-cut arithmetic on native Parquet

Four producer files × three record group sizes × three rotated rounds, exact serialized output, emission order, leaf SHA, geometry and statistics across unchanged, inverse/rotate, early warm prefix, and combined lanes. Cut-only histories matched after every record with fixed, page, record and content modes, including custom divisor inputs.

At the production 4 KiB grouping target, the LZ4 file favored combined mode in all three comparisons (0.72×, 0.63×, 0.81×) but one unchanged pair differed 2.37×. At the other production 32 KiB target the same fixture's ratios were 0.93×, 1.12×, 1.21×. Several wide observations were dominated by A/A spread. Do not default inverse/rotate or change group widths. LR407's fractional reciprocal is a better isolated scalar candidate, queued for direct native process-CPU checks in MA1090.
