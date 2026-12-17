# DF123 ideas (beyond mission, unmeasured unless noted)
- D123-A LIST creation time: manifest reads remain ~80% of a cold page; a namespace-resident creation time would
  remove them but DF77 rejected it because LIST must surface manifest failures (TestDF68ListObjectsV2ManifestError).
- D123-B loadManifestBytesV does packLookup and then casReadH looks the record up again (~5% of a cold LIST row).
- D123-C ServeHTTP decodes every query with url.ParseQuery for dispatch (7 allocs per request with a query);
  presigned requests still parse the query twice more for auth.
- D123-D encoding-type=url LIST escapes '/' in keys and prefixes; real S3 clients accept it (botocore leaves
  caller-set encoding undone), but whether '/' should stay literal is a wire question for an owner.
