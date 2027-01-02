-- same_element: both in one element
SELECT count(*) AS n FROM pypi d WHERE JSON_EXISTS(d.doc, '$.affected[*] ? (@.package.name == "tensorflow" && @.package.ecosystem == "PyPI")')
-- flat_trap: one each, not in one element
SELECT count(*) AS n FROM pypi d WHERE JSON_EXISTS(d.doc, '$.affected[*] ? (@.package.name == "tensorflow")') AND JSON_EXISTS(d.doc, '$.affected[*] ? (@.package.name == "tensorflow-gpu")')
-- correlated_range: an event pair in one range
SELECT d.id FROM pypi d WHERE JSON_EXISTS(d.doc, '$.affected[*].ranges[*] ? (@.type == "ECOSYSTEM" && exists(@.events[*] ? (@.introduced == "0")) && exists(@.events[*] ? (@.fixed starts with "2.1")))') ORDER BY d.id
-- rare
SELECT d.id, JSON_VALUE(d.doc, '$.summary') AS s FROM pypi d WHERE JSON_EXISTS(d.doc, '$.aliases[*] ? (@ == "CVE-2026-54008")') ORDER BY d.id
-- common
SELECT count(*) AS n FROM pypi d WHERE JSON_EXISTS(d.doc, '$.affected[*].ranges[*].events[*] ? (@.introduced == "0")')
-- value_types
SELECT JSON_VALUE(d.doc, '$.database_specific.severity') AS sev, count(*) AS n FROM pypi d GROUP BY JSON_VALUE(d.doc, '$.database_specific.severity') ORDER BY n DESC, sev
-- unnest_group: packages by advisories
SELECT a.name, count(*) AS rows, count(DISTINCT d.id) AS advisories FROM pypi d, JSON_TABLE(d.doc, '$.affected[*]' COLUMNS (name text PATH '$.package.name')) a GROUP BY a.name ORDER BY rows DESC, a.name LIMIT 25
-- versions_group: large arrays
SELECT a.name, count(*) AS n FROM pypi d, JSON_TABLE(d.doc, '$.affected[*]' COLUMNS (name text PATH '$.package.name', NESTED PATH '$.versions[*]' COLUMNS (v text PATH '$'))) a WHERE a.v IS NOT NULL GROUP BY a.name ORDER BY n DESC, a.name LIMIT 20
-- siblings: two nested paths are a union, not a product
SELECT d.id, a.i, a.name, a.j, a.v, a.k, a.t FROM pypi d, JSON_TABLE(d.doc, '$.affected[*]' COLUMNS (i FOR ORDINALITY, name text PATH '$.package.name', NESTED PATH '$.versions[*]' COLUMNS (j FOR ORDINALITY, v text PATH '$'), NESTED PATH '$.ranges[*]' COLUMNS (k FOR ORDINALITY, t text PATH '$.type'))) a WHERE d.id LIKE 'PYSEC-2021-1%' ORDER BY d.id, a.i, a.j NULLS LAST, a.k NULLS LAST
-- three_deep
SELECT e.t, count(*) AS n, count(e.intro) AS introduced, count(e.fixed) AS fixed, count(e.last) AS last FROM pypi d, JSON_TABLE(d.doc, '$.affected[*].ranges[*]' COLUMNS (t text PATH '$.type', NESTED PATH '$.events[*]' COLUMNS (intro text PATH '$.introduced', fixed text PATH '$.fixed', last text PATH '$.last_affected'))) e GROUP BY e.t ORDER BY e.t
-- join_packages: documents with typed records
SELECT p.name, p.rank, count(DISTINCT d.id) AS advisories FROM pypi d, JSON_TABLE(d.doc, '$.affected[*]' COLUMNS (name text PATH '$.package.name')) a, packages p WHERE p.name = a.name AND p.rank <= 200 GROUP BY p.name, p.rank ORDER BY p.rank
-- left_join: a document without elements stays
SELECT count(*) AS rows, count(a.url) AS urls, count(DISTINCT d.id) AS docs FROM pypi d LEFT JOIN JSON_TABLE(d.doc, '$.references[*] ? (@.type == "FIX")' COLUMNS (url text PATH '$.url')) a ON true
-- severity_join: two nested arrays of one document, each by its own
SELECT s.t, count(*) AS n FROM pypi d, JSON_TABLE(d.doc, '$.severity[*]' COLUMNS (t text PATH '$.type', score text PATH '$.score')) s WHERE s.score LIKE '%AV:N%' GROUP BY s.t ORDER BY s.t
-- missing_null: what is not there, null, and there
SELECT sum(CASE WHEN JSON_EXISTS(d.doc, 'strict $.withdrawn') THEN 1 ELSE 0 END) AS there, sum(CASE WHEN JSON_EXISTS(d.doc, 'strict $.affected[*].database_specific.x ? (@ == null)') THEN 1 ELSE 0 END) AS nul, sum(CASE WHEN JSON_VALUE(d.doc, '$.withdrawn') IS NULL THEN 1 ELSE 0 END) AS none FROM pypi d
-- wrong_type: a text asked as a number is unknown, not an error
SELECT count(*) AS n FROM pypi d WHERE JSON_EXISTS(d.doc, '$.affected[*].versions[*] ? (@ > 3)')
-- by_index: places in arrays
SELECT count(*) AS n FROM pypi d WHERE JSON_VALUE(d.doc, '$.affected[0].ranges[last].type') = 'GIT'
-- go_imports: three levels, distinct symbols
SELECT x.path, count(DISTINCT x.sym) AS n FROM go d, JSON_TABLE(d.doc, '$.affected[*].ecosystem_specific.imports[*]' COLUMNS (path text PATH '$.path', NESTED PATH '$.symbols[*]' COLUMNS (sym text PATH '$'))) x GROUP BY x.path ORDER BY n DESC, x.path LIMIT 20
-- gh_types
SELECT JSON_VALUE(d.doc, '$.type') AS t, count(*) AS n, min(JSON_VALUE(d.doc, '$.repo.id' RETURNING bigint)) AS lo, max(JSON_VALUE(d.doc, '$.repo.id' RETURNING bigint)) AS hi, sum(JSON_VALUE(d.doc, '$.actor.id' RETURNING bigint)) AS s FROM gh d GROUP BY JSON_VALUE(d.doc, '$.type') ORDER BY t
-- gh_numbers: an exact comparison of numbers
SELECT d.id FROM gh d WHERE JSON_EXISTS(d.doc, '$.payload ? (@.number >= 40000 && @.action == "opened")') ORDER BY d.id
-- gh_labels
SELECT l.name, count(*) AS n FROM gh d, JSON_TABLE(d.doc, '$.payload.issue.labels[*]' COLUMNS (name text PATH '$.name', color text PATH '$.color')) l GROUP BY l.name ORDER BY n DESC, l.name LIMIT 20
-- bots: two fields of the document
SELECT JSON_VALUE(d.doc, '$.repo.name') AS repo, count(*) AS n FROM gh d WHERE JSON_VALUE(d.doc, '$.type') = 'PushEvent' AND JSON_VALUE(d.doc, '$.actor.login') LIKE '%[bot]' GROUP BY JSON_VALUE(d.doc, '$.repo.name') ORDER BY n DESC, repo LIMIT 10
