# MA4098: long and F32 controls for the existing kind-8 plane window

Small native BF16 MA4058 arms varied the serialized plane span
without changing the format. Check actual larger 2 MiB tensors
(2 per store) from pinned OLMo base and Pythia F32 revisions,
and a separate pinned OLMo Instruct BF16 revision. Compare 16/32/64/128/256 KiB planning windows on ext4,
count real allocated blocks and authenticated codec source bytes for
edge, scatter, dense and 2 MiB wide reads, signed whole/ranges and
normal/race. Sample count is bounded; prefer or force the structural
representation only in the same test lane, not as a default policy.
Hold any span with a meaningful dense/wide regression unless an
independent guard is validated on actual data.
