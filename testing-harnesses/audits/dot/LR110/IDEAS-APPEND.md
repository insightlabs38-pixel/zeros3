# Follow-ons

- Test native export/verify/import with a recognizable preview version.
  Each residual must reference one whole authenticated declared-base
  chunk, have bounded stored/decoded geometry and explicitly check the
  final target digest. Old readers must refuse the new version.
- Optional local-base path only: sketch top-one at bounded base scale;
  avoid making remote/missing/unpriced virtual chunks prerequisites or
  re-reading the entire base on poor-compression controls.
- Add physical warm/cold and burst measurements before considering a
  default. The modeled benefit is on wire bytes, not store size.
