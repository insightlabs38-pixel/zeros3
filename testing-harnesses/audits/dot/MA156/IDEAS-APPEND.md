# MA156 follow-ups

- Frame-correct first-block pricing is useful for isolation, but
  unchanged winners argue against promoting it alone.
- Add real cost of sample reads and lifetime of CPU use before assuming
  a sub-percent storage benefit pays for background recode. Check
  staging windows with real pack handles rather than an in-memory reader
  stand-in. Reuse prior reads only with exact ownership and error rules.
- Candidate policy should price heavy-tail records adequately without
  reserving expensive full recode for samples that cannot change the
  winner. The widest candidate exclusion was often a larger problem
  than the arithmetic within the incumbent ranking.
- The no-default preview intentionally does not add a CLI option or
  format. Retain it beside exact baseline for reproducibility.
