# MA3117 · Typed describe dispatch on the DF94 native writer

This is a port of the known MA2538 idea, not a new envelope or a wire
change. The current native path sent already typed inputs through
synthetic URL encode/decode for every item. The untouched writer now
has an exact direct-dispatch candidate. The real v1 query still
preserves both closure flags.

Normal and race each matched 120 signed batches and the ordinary
signed GET controls. Profiled allocations fell 24–25% in bytes and
52–61% in allocation count for 16- and 256-object batches with
additional retained/missing controls. Timing moved on the unchanged
control as well, so no broad throughput claim. MA3126 qualifies the
clean port on exact DF95/96 source.
