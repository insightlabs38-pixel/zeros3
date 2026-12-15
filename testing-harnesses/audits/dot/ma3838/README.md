# MA3838: clean deferred CARv2 trailer index
This clean patch delays construction only until the served clip reaches
the trailer. It does not change the index builder, recipe, caching options,
or range geometry. A warmed parsed table stays memo-free after a header
read; trailer and whole read paths remain exact.

Four pinned public go-car fixtures (v1; indexed, indexless and small v2)
passed exact original-byte replay and clips under ordinary and race.
Three fixtures additionally exercised 12 signed native clips and three
whole signed reads per lane, with no fallback counter increase. The
candidate producer identity and linux/amd64 and linux/arm64 builds passed;
both patch directions reproduced exact source bytes. MA3834 separately
records the retained ownership numbers at 4 MiB and 96 MiB cache caps.

Patch base: DF108/109 read-only a3312015460ea99e451a681aafd875b38edab760
(engine e2c932bf3eee8a0f2dc6aff50bfde26d0fc24d47).
