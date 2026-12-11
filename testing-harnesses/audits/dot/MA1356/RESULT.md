# MA1356: classify LIST descriptor churn before grouping

In this prototype a page is grouped only if a configured small
descriptor cache can be exceeded by distinct packs in a short
initial locator sample. Normal cache sizes skip the sample.
Creation times from checked manifests still return in key order.

The classifier grouped only the deliberately saturated fixture.
Its 1,000-row internal read fell from 2.48 to 1.22 ms median
and 769 to 429 KB allocated, with 1,000 to 72 physical opens
and lower wall in all seven pairs. A small-cache but clustered
fixture skipped grouping and remained around 0.97 ms with 46
opens. Both default-cache fixtures also skipped grouping.
All creation-time vectors matched exactly.

The result is for synthetic layouts and a direct helper, not
end-to-end signed LIST or concurrent maintenance. Keep this as
a scoped candidate until those independent checks pass.
