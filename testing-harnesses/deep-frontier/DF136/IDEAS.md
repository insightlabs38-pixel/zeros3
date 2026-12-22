# DF136: beyond the mission
- The optimizer could seed its matcher with the diagonal too, for versions of tables and fields without a description. It needs its own economics: the seed costs a probe per position.
- Raising the depth of an existing record together with its dependents would let `adopt` replace a pin after the optimizer ran.
- Whole reads of windowed deltas hash every byte twice. A digest over the frame digests would prove an object once (engine-wide; needs a record change).
