# Schema fixtures

These fixtures use synthetic member names, versions, digests, and environment-key references.
The invalid plan fixtures cover self-dependency and two-step dependency-cycle rejection.
The observed report is deliberately synthetic; no local machine observation is included.

The `invalid/` files exercise rejection of unknown fields, duplicate IDs, unsupported schema
versions, literal secret values, inline shell, and weakened trust. They are test inputs only and
do not represent permitted configuration.
