# MA2159: One-buffer grouped authority seal writer

Size the validated index fields, encode into the final frame, and reserve its trailer bytes in the same slice. The caller still chooses the trailer position with the original rules, writes one identical checksum-protected suffix, syncs and publishes its original state in order. There is no new wire format or durability policy.

[MA2154](../ma2154/) measured 72–85% fewer allocated bytes while encoding actual native index entries. Those are isolated CPU/allocation measurements, not durable append throughput. The focused actual rollover test proves the whole stored seal and trailer match the original framing expression, then reopens the same committed records.

Apply on pinned DF81 `4074ce8`, engine `2b26868d2e9e4e12e28a85f44b990392130b5a36`. Independently usable, but combine with other patches from the pristine engine and regenerate source identity once.

Ten focused cases and eight race cases passed, with 144 identical proof/layout rows, 54 exact signed responses, both Linux builds and clean portable application.
