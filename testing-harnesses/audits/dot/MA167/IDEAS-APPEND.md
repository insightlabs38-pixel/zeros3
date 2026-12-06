- Defer allocation of private buffers on a first-and-only recipe if the
  approximately 69 KB overhead matters in store-open budgets.
- Study actual native durability group widths before translating the LR104
  72-row recipe dictionary to a persisted construction.
- Keep current validation and verified-page use scoped to one replay.
