# FinCEN BSA XML 2.0 schemas

This directory holds the FinCEN BSA XML Schema 2.0 files. The files are byte-for-byte copies of the files that FinCEN publishes. Do not edit them.

- Source: https://www.fincen.gov/system/files/schema/base/
- Retrieved: 2026-11-24
- Checksums: `SHA256SUMS` (the `go test` suite compares each file to this list)

| File | Version comment in the file |
|------|-----------------------------|
| `EFL_8300XBatchSchema.xsd` | v1.0 (03/15/2019) |
| `EFL_CTRXBatchSchema.xsd` | v1.2 (12/17/2021) |
| `EFL_DOEPXBatchSchema.xsd` | v1.0 (03/14/2019) |
| `EFL_FBARXBatchSchema.xsd` | v1.2 (7/31/2018) |
| `EFL_SARXBatchSchema.xsd` | 1.2 (12/17/2021) |
| `BSA_XML_2.0.xsd` | Last change 12-17-2025 (Real Estate Report elements) |
| `FinCENReferenceCodes.xsd` | version 1.5, last change 02/05/2026 |
| `Schema/ISM/IC-ISM.xsd` and `Schema/ISM*/CVEGenerated/*.xsd` | IC-ISM version 13 |

The five `EFL_*XBatchSchema.xsd` files are the batch schemas, one for each form type. Each batch schema redefines `BSA_XML_2.0.xsd`. `BSA_XML_2.0.xsd` imports `FinCENReferenceCodes.xsd` and `Schema/ISM/IC-ISM.xsd`. The `Schema/` directory keeps the same layout as the FinCEN site, so the relative imports in `IC-ISM.xsd` resolve.

## Offline validation

Some official files refer to remote locations. Some of these locations do not resolve (for example `https://www.fincen.gov/sites/default/files/schema/base/BSA_XML_2.0.xsd` and `https://www.fincen.gov/codes`). `catalog.xml` is an OASIS XML catalog that maps these locations to the local files. With `xmllint` (libxml2):

```
XML_CATALOG_FILES=data/xsd/catalog.xml \
  xmllint --nonet --noout --schema data/xsd/EFL_CTRXBatchSchema.xsd batch.xml
```

The batch files in `data/samples` (`*_batch.xml`) validate against these schemas. The test `TestSamples_ValidateAgainstOfficialXSD` runs this check with `xmllint`. If `xmllint` is not installed, the test is skipped.

The batch schemas declare `vc:minVersion="1.1"`. Processors that support only XSD 1.0, such as libxml2, ignore this attribute and can compile the schemas.

The default `Validate()` method, the HTTP `/validator` endpoint, and `fincen validate` do not use these files. They check the library's field and attribute rules only. A successful result does not mean that FinCEN would accept the file.

The optional package `github.com/moov-io/fincen/pkg/schema`, `/validator` with `xsd=true`, and `fincen validate -xsd` validate a batch file against these files. `embed.go` in this directory bundles the files with the module, so these checks do not use the network or `xmllint`. A file that passes schema validation can still be rejected by FinCEN, because the BSA E-Filing System also applies business rules.

## Check for new official files

`make check-xsd` downloads each file in `SHA256SUMS` from the source URL and compares it with the checksum in `SHA256SUMS`. It also reads the `import`, `include`, and `redefine` elements of each downloaded file and shows relative locations that are not in `SHA256SUMS`. The command uses the network. The normal `go test ./...` run does not use the network.

```
make check-xsd
# or
go run ./scripts/xsdcheck -dir data/xsd
```

Each line of the output shows a status and a file:

- `SAME`: the official file is the same as the bundled file.
- `DIFFERENT`: the official file has a different SHA-256 checksum. FinCEN changed the file.
- `ERROR`: the command cannot download or read the file. For example, FinCEN removed or moved the file, or the site is not available.
- `NEW`: an official file refers to a file that is not in the bundle. Add the file.

The command shows each line when the check of the file is complete. It exits with 0 when all files have the status `SAME`, 1 when a file has a status other than `SAME`, and 2 for an incorrect flag or when `SHA256SUMS` cannot be read. Use `-base-url` to compare with a different location and `-timeout` to change the timeout for each download.

The GitHub Actions workflow `FinCEN Schema Check` (`.github/workflows/xsd-check.yml`) runs `make check-xsd` each week and when you start it manually. On pull requests, it runs only when the pull request changes the check or the files in `data/xsd`, so a problem on www.fincen.gov does not block other pull requests. The maintainers of this repository examine the result of the workflow. GitHub sends a failure email for a scheduled workflow only to the user who last changed the `cron` line, and stops scheduled workflows after 60 days with no repository activity. Thus also run `make check-xsd` before a release. When the check fails, look at the job output and update the bundle.

The FinCEN site does not show a list of the files in the schema directory. Thus the command finds new files only when a bundled file refers to them. To find a new batch schema (for example a new form type), read the FinCEN XML user guides. `docs/efile.md` has links to them.

## Update the schemas

1. Run `make check-xsd` to find the changed and new files.
2. Download each changed or new file from the source URL. Keep the same file names and directory layout.
3. If a file has a new import or include, add the file. If the new location is remote, add an entry to `catalog.xml`.
4. Update `SHA256SUMS`:

   ```
   cd data/xsd && find . -name '*.xsd' | sed 's|^\./||' | LC_ALL=C sort | xargs sha256sum > SHA256SUMS
   ```

5. Update the table and the "Retrieved" date in this file.
6. Run `go test ./...` and `make check-xsd`. Make sure that the samples in `data/samples` still validate. If a change in a schema changes the rules for a form, update the library and the tests.
