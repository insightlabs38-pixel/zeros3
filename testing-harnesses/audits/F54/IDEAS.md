# F54 ideas beyond scope (each with the evidence that suggests it)

1. **ULog demultiplexing.** Splitting a ULog file's data messages by msg_id before coding moved the oracle from 0.309 to 0.215
   (-30%, code/ulg_demux.py) where rows and text gain nothing. It needs a parser of the format header and a reversible
   interleave list, so it is a container codec, not a row codec.
2. **Recode existing compressed records.** `repack -recompress` copies static records as they are (raw/compat), so stores written
   before `packrow` keep pin sizes. A bounded recode pass in maintenance, priced against the CPU budget, would carry the -21% to -41%
   store gains to old data.
3. **Cross-column predictors.** Entropy of LAS colour and FITS columns given a neighbour column was 3-5% lower than per-column
   prediction. A per-field "predict from field j" choice fits in the row record's field header.
4. **Rows longer than 512 bytes.** SEG-Y trace headers repeat every 240 + samples·4 bytes; the lab at R ≤ 1024 gained 6% on
   viking_small, the native search caps at 512 for CPU. A two-level stride (header block inside a long row) would cover it.
5. **Numeric fields in text tables.** 0003 static-codes transposed text. Parsing decimal fields into integers with a scale and
   coding them as nx columns could bring CSV stores near their binary equivalents and repay 0003's CPU; the planner's price
   should then see text tables so it stops paying for them twice.
