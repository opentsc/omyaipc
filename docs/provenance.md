# Public Tree Provenance

- Origin: `https://github.com/opentsc/omyaipc.git`
- Source HEAD: `87f9d6363cea69c4e7a695087140675632435ea3`
- Working-tree fold-in: the public export includes the three dirty staging files `README.md`, `scripts/doctor.sh`, and `tests/doctor-test.sh`.
- History: no Git history merge was performed; this is an additive file export.
- Canonical/export-only policy: the canonical root workspace is authoritative. Only the approved public paths are exported into it; staging metadata, private/root-owned content, and existing root files remain outside the export. Public documentation and fixtures must contain no private values.

## Folded dirty-file provenance

The three staging files were dirty at import time. SHA-256 values below make both the imported baseline and the current canonical fold auditable; they do not imply that a Git history merge occurred.

| Path | Staging `HEAD` (imported baseline) | Staging worktree | Canonical current |
|---|---|---|---|
| `README.md` | `sha256:2747980d6444662e5c5fef92273bd08a752936d8632ce445bd587ea4b75ca6c4` | `sha256:f32886c6ee65da6390599fb31b2cbe015735f24e368ade2580b4177772f4b61a` | `sha256:51133b1d80515a59c930bde4f3971ebd99209928344b46b71d68e927cb5bfc17` |
| `scripts/doctor.sh` | `sha256:7ab0eec6f720cd46187c7fb155912b6762f4087b7c17e28a7a5981906e65ec02` | `sha256:6f9fb2cc63f3f73ee71b7f262b785efe8f3a351b0b2597b181f0211b86440b66` | `sha256:2171fc7ca8417180cb11bf642daa67c0b93a91dbd762d2ca5d55a07368912e4d` |
| `tests/doctor-test.sh` | `sha256:758a5c4dca2c293657eddd1eada1a5ffd17c405a493ef583054e99514dc806de` | `sha256:490d53c52849a0416ba1583d2b9e92eedf809f3170033fda5a8cebea2011fae9` | `sha256:428823bd8a20da0a17204a9713365e0a38d63a03f90bd1800737d7e9d955ded6` |

The exact SHA-256 digest of the staging worktree patch for these three files is `sha256:945d31ea84e3d5da2d2fb2b32c1f2db7edf984c8061758b50aa5a2dc0a439288`. The canonical current values include the intended fold into this root and are not asserted to equal the staging worktree because no history merge was performed.
