# Qualification

- Exact patch reapplication and standalone Go 1.27 build and vet passed.
- Native fixture output bytes remained identical for all experiment
  modes. Baseline and one-parse error string/class matched on valid,
  wrong hash, wrong UUID, unsupported format, chunk length, total,
  invalid hex and truncated input.
- Fold qualified native digest equality plus a forced 99-unique-to-
  12,000-unique drift, the independent raw occurrence cap, and a
  conflicting length after early fold.
- Affected native run passed 40 top-level targets, including full-format
  and delta import/export, process-kill recovery, materialization
  across tiers, and both one-million inventory tests.
- Targeted race run passed nine top-level tests:
  ^Test(Bundle_(RoundTripPreservesIdentityAndDeduplicates|ExportIsDeterministicAndAtomic|ExportIndependentOfPhysicalRepresentation|ParserMutationMatrix)|BundleDelta_(ExportImportRestoresTargetOverBase|BaseIdentityFailsClosed|CorruptBaseReferenceFailsThenConverges|ExportDeterministicAndIndependentOfPhysicalRepresentation|ParserMutationMatrix))$
- Full repository suite and real remote endpoint tests were not run.
