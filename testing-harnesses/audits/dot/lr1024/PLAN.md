# LR1024: a second Parquet client cohort, not another assumed suffix width

Record Apache Arrow Python 26.0.1's real file-interface read extents
for metadata-only, one-column and first/last projections across the
eight exact LR1022 files. Toggle Arrow's data pre-buffer knob, keep one
I/O thread, and require byte-identical inputs and equal results against
native file access. Separate constructor bytes from query reads and
price duplicated/adjacent metadata requests as actual observed.
No claims about HTTP SDK strategies, device I/O or wall time.
