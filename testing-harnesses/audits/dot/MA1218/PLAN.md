# MA1218: separate compact index rows from fuller cache accounting

Keep MA1212's compact verified index as an independent factor.
On signed three-store raw/DEFLATE/LZRC traces compare old wide rows
with compact offsets, crossed with wire-only or wire-plus-array
charging. Measure actual parse/admission churn, modeled retained wire/
arrays, CPU/allocation and origin wire bytes under explicit small
caps and a roomy control. No cache-default change in this experiment.
