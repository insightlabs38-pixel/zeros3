# MA4642: exact binary root reserve, signed qualification

The root encoder now reserves its exact wire length and refuses an
unrepresentable entry count before allocating. The limit is the
existing decoder limit. Original header/ref validation, entry order,
byte format and complete checksum are unchanged. This is not the
JSON registry writer or a rollout.

[MA4622](../ma4622/README.md) measured 10.78→4.79 MB allocation for a
65,536-entry encode with identical bytes and mixed timing. This
clean owner patch passes six existing DF119/DF38/DF43 groups both
normally and under race, including signed proof, protection-set,
capture, release and recovery. One producer stamp, both Linux
builds and exact inverse passed.
