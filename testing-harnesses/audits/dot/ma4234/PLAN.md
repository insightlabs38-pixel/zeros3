# MA4234: measure the real consequence of a model selection reversal

The finer MA4224 grid has both stock and top-only selecting ZN7 at
read weight 360, while actual typed-base pricing drops it on both
histories. Set that one diagnostic weight for the actual publication
run, keeping the controlled checkpoint-step ordering and all other
policy inputs identical. Verify which choice is physically selected
after round-trip. Compare exact signed reads and archived native bytes,
pack source/calls on 4/128/512 KiB and whole scopes, verified chunk
cache off and a bounded warm session, and physical ext4 retention.

The 360 weight is a chosen comparison point, not a new default or a
new calibration. Hold or refine if the observed byte/read or storage
effects disagree with the model. Packed-source counters are not
latency or device bandwidth; no temporary engine control is enabled
outside this experiment.
