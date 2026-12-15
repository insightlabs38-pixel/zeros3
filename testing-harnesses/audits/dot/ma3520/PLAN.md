# Cold versus warm multipart index, with write cost
MA3516 measured one potentially expensive build and strong warm
deletes. Make the tradeoff observable: two stock arms, independent
cold builds and a primed warm arm; eight position-balanced signed
delete pairs at 16,384/65,536 synthetic uploads and 16/1,024 distinct
bucket names. Every cold/warm visit count must match classification.
Measure real durable create/abort loops with versus without counts,
separately from the cold build, and verify the retained map and counts.
This is an amortization experiment, not automatic index promotion.
Use short representative race batches for exactness.
