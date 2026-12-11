# MA1455: qualify the bounded ordinal DEFLATE probe reuse

The cold dictionary selector shares one existing compressor and keeps only 128 one-byte probe statuses, indexed by aligned sample ordinal. It does not retain input bytes, alter read ordering, or skip a source read or its error. No scoring, record encoder policy, validation, format or stage-budget change. The wrap is local to one cold selector call.

[MA1453](../MA1453/RESULT.md) showed exact samples across 28 size/budget/error combinations, about 1.09 MB less allocation per sampler pair, and 14–50% lower measured probe time. This patch's clean native staging reproduced all three independent stock pack fingerprints and verified every complete packed record. Whole cold-stage speed is not generalized from the probe result.

Seven normal and seven race checks passed. The first race invocation reached its 180-second Go test limit after five passes; only its two unfinished DF51 cases were rerun, both successfully. The generated source stamp and unchanged producer-key values verified, the patch reconstructed without fuzz, and Linux amd64 and arm64 built. [Patch](cold-ordinal-compression-probe-df7172.patch) · [Normal](focused.log) · [First race results](race-first-passed.log) · [Resumed race cases](race-remaining.log)
