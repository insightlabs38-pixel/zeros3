# MA969: qualify the short single STORED bypass on top of the existing cap

The reusable patch reapplies MA949 to pristine DF64 and bypasses its redundant read-ahead window only for a single STORED overlap of at least 256 KiB and a response at most 1 MiB. Existing body opening, decode-work charging, output length and authentication are unchanged. It does not contain the independent front cap or worker/cache changes, and should not be combined with MA958.

Two fresh release-derived fixture shapes passed 72 signed and 18 direct native ranges, plus two byte-identical whole reads. The >1 MiB and small-entry fallbacks, DEFLATE, crossing and raw cases remain scoped controls. Producer identity, DF64 descriptor, selected race tests and both Linux standalone builds passed; patch reapplied with zero fuzz. SHA-256: ac9925a12b8f930e80869b2565ea2f93857646a5789b380ad1fdf5eae1849784.

Performance evidence is MA966 (wide 512 KiB allocation −16%, 80/80 exact logical/pack counter pairs). No additive throughput or full-suite claim.
