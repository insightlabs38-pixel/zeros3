# MA4756: grouped writer proof under local response corruption

Repeat the exact 8-live adjacent holdout with controlled bit flips in
the first grouped HTTP response's pack-record header or raw payload.
Do not alter stored source objects. Assert the writer rejects each
group, falls back exactly once to the normal authenticated path, and
produces the same canonical pack ID, signed bytes and grace/collection
outcome as stock. Ordinary and race. Count the wasted GET bytes as a
negative control; do not derive retry likelihood from an injected fault.
