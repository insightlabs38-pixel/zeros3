# MA3311: Compact DF99 stale history, leave transport ownership alone

Qualify only MA3308's compact recent ring. Each finished object
retains the same unique digest slice and terminal success bit,
not its full step, closure, descriptor or missing-map. Do not
change authPrepared.close, bytes.Reader lifetimes, upload gates,
error recovery, ring indexing or fallback order. Test exact
stale/overlap clock around ring wrap, real authority batches
and no-batch fallback, partial outcome and lost reply, mixed
native windows and producer/architecture/inverse parity.
