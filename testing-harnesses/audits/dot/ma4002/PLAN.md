# MA4002: deterministic real ZN7 serving fixture
The native sibling-object fixture did not guarantee that the
global optimizer selects ZN7. Use the existing test's
authorized local group migrator on the same inert generated
data to produce a genuine ZN7 record; benchmark only after
verifying that actual form is active. Compare signed ranges
with no service fallback, irrespective of how the plan was
selected. Keep the separately passing DF110 global-selection
result from the original phase; do not rerun it for this
fixture adjustment. No production code/parameter changes.
