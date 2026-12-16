# LR1076: bounded segmentation oracle for measured Bloom gaps
Use genuine LR1070-style Parquet metadata coordinates from MA4468 wide
files. Compare stock, fixed 32 KiB, per-filter boundaries and a small
dynamic-programming frontier over exact observed boundaries. Price
independently authenticated member bytes for whole filter, header and
mixed probes. This is model-only, conditional on what is read and where;
native MA4470 and subsequent clean tests own real ReadAt bytes and costs.
