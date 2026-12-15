# History prune frame emission without buffering all payloads
Current pruning materializes all JSON frame buffers before
format publication and apply. Price a frame visitor without
changing the production apply path. Preserve order, byte-size
cut boundaries and JSON payload exactly; check immediate
emit-error propagation. Compare cumulative allocation and
heap at output boundaries in grouped and wide-key plans.
Only consider applying incrementally after exact bounded
pricing and a separate durability/order qualification.
