Response samples copied from the public Site24x7 API reference
(https://www.site24x7.com/help/api/), with the docs' JSON typos fixed
(missing commas, "..." elisions removed, screenshot URLs shortened; sample keys, usernames and passwords replaced by REDACTED). The names and IDs are Site24x7's own example data, not
from any real account. Recorded responses from real accounts go in
testdata/fixtures/recorded/ only after scrubbing and human review.

Some samples in the docs hold one record. Where a list command needs two to test filters,
a second record was added by hand with made-up IDs and names (`192.0.2.x` addresses,
`example` hosts). Such a record has no counterpart in the docs. Secrets in the samples
(keys, passwords, share links) are kept as `REDACTED` so tests can check they never reach
compact output.

`sla_executive_summary_live.json` is not from the docs. It holds made-up values in the shape the live API returns when no SLA is configured (see `testdata/docs/t8_endpoints.md`).

`threshold_profile_shapes.json` is not from the docs. It is a synthetic profile written by hand with
made-up names and IDs, one attribute for each value shape a threshold profile can carry.
