Normal, race (including all 13 quiet/merge crash cuts), and retire-all
already passed. Both test binaries match their independent checked scratch
receipts. Linux amd64 also compiled and its exact artifact is present.
Linux arm64 linked but ext4 rejected the final executable copy. Resume
only the missing arm64 output at its checked alternate and then verify
the complete patch/inverse. Do not compile or run any matching prior
phase again. The session that attempted arm64 has stopped.
