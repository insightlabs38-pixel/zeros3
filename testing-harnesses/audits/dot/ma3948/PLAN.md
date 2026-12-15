# MA3948: standalone one-allocation key reconstruction
Replace clone-plus-growth in the decoder with a single owned
exact-length slice after the same length checks and reads.
No extra retention of the source page, no shared backing between
decoded rows, and no change to error, order, tree or object checks.
Small/high-entropy controls of LR950 favored it in allocation calls;
do not borrow live on-disk timing. Verify complete owned values,
source-buffer reuse and independent row lifetime, inherited real
checkpoint/portable normal and race, producer, both Linux and
exact forward/inverse.
