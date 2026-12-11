# MA1264: verify close-aware body with locally cancelled Go HTTP

Exercise the MA1262 primitive through the actual Go HTTP transport on a
plain local test server. Confirm the transport has called Read while
the controlled source is still waiting, cancel the request, and check
that Do returns without releasing the source until the delayed ReadAt
has actually finished. Plain HTTP here is only a body-lifetime harness;
this is not an authentication change, exploit test, retry path, or
production integration.
