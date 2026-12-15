# MA3934: standalone metadata row prefix optimization
Use the existing safe, width-independent prefix helper only at
metadata row encoding. The dependency is already part of the standard
library-only engine. Require original scalar row bytes including
arbitrary binary keys and boundary lengths, existing verified snapshot
and metadata checkpoint checks, the producer stamp, both Linux
architectures, and exact forward and inverse application. No format or
read path changes. MA3926 is the separately measured control.
