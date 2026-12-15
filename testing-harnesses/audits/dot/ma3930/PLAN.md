# MA3930: four-entry bounded reuse across actual signed frames
MA3922 shows one signed COPY frame groups alternating operations
once per touched base, while repeated frames revisit bases. Test
up to four verified extent entries within the same aggregate 256 KiB
request byte cap, not a slice per open base. Compare one/two/four
shared slots with per-base and disabled controls on one/four frame
signed descendants. Maintain exact declared-length check, no
locator/FD persistence, strict aggregate cap and original whole
fallback. No promotion before timing/corpus/size holdouts.
