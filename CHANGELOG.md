## v0.7.1 (Released 2026-12-31)

FIXES

- fix: anchor the date and time patterns of primitive types during validation, while keeping partial Form 8300 birth dates valid (#206)
- fix: enforce the SAR occurrence limits of the official FinCEN schema during validation (#207)

BUILD

- deps: update `github.com/moov-io/base` to v0.69.4 (#204)
- deps: update documentation dependencies (#201, #203, #205) and GitHub Actions workflows (#202)

## v0.7.0 (Released 2026-12-22)

FIXES

- fix: `Validate()` now requires the child elements that the official FinCEN batch schema requires: SAR `PartyNameTypeCode`, SAR `OrganizationTypeID`, SAR `EventValueText`, FBAR `PartyIdentificationNumberText` and `PartyIdentificationTypeCode`, and Form 8300 `PhoneNumberText`. The CTR `OrganizationTypeID` now accepts only the CTR codes 1, 2, 4, 5, and 999. A file that passed `Validate()` or `/validator` before can now fail (#193)
- fix: `Validate()` now sends the party type code to the `Validate(args ...string)` methods of child elements. Before, those methods ran with no arguments, so the party-type rules of `PartyName`, `Address`, `PhoneNumber`, and `PartyIdentification` did not run. The party-type rules of Form 8300, FBAR, and SAR now match the FinCEN XML Schema User Guides. A file that passed `Validate()` or `/validator` before can now fail (#194)

IMPROVEMENTS

- service: `/validator` and `/reformat` do not accept a request body that is larger than 32 MiB (33554432 bytes). For a larger body, they return `413 Request Entity Too Large`. Before, the server had no total limit: it kept up to 32 MB of the file in memory and wrote the remaining part to temporary files. Set the `FINCEN_MAX_UPLOAD_BYTES` environment variable or `Fincen.Uploads.MaxBytes` in the config file to change the limit. In Go, use `service.WithMaxUploadBytes` with `ConfigureHandlers` (#192)
- service: the service parses multipart uploads in memory, and it uses the upload limit as the memory limit of the multipart parser. The CLI `-version` flag and the new `GetVersion()` function use the module version from the build information when the build does not set the version (#196)

DOCUMENTATION

- docs: the README and the Go library docs name v0.6.4 as the latest release, and they say that master has validation fixes that are not in v0.6.4. The acknowledgement steps use `fincen.ReportSubmission`. The Docker link in `docs/index.md` uses the `/fincen` path (#196)

BUILD

- deps: update `github.com/moov-io/base` to v0.69.3 (#195, #200)
- deps: update `rubyzip` to v3.9.0 and other documentation dependencies (#197, #199)
- ci: update GitHub Actions workflow dependencies (#198)

## v0.6.4 (Released 2026-12-17)

FIXES

- fix(sar): write `AccountClosedIndicator` before `PartyAccountAssociationTypeCode`. Before, a SAR that reports a closed subject account (Item 27e) failed the official schema with SAR error A18 (#185)
- fix(batch): `GenerateAttrs` counts the SAR `ActivityAttachmentCount` and `AttachmentCount` root attributes from the `OriginalAttachmentFileName` values. Before, it wrote 0 for a SAR with an attachment, and `Validate()` accepted any value for these attributes. Now `Validate()` returns an error when the values in a SAR batch file are not equal to the attachments in the file. FinCEN also rejects such a file (SAR errors A13 and A14) (#189)
- fix(cmd): `fincen summary` shows the `ActivityAttachmentCount` and `AttachmentCount` values of a SAR batch file. Before, it showed 0 (#190)
- docker: the image from `Dockerfile.openshift` (`make docker-openshift`) builds and starts. Before, the build stopped with "error obtaining VCS status", and the image did not have `/configs/config.default.yml` (#184)

DOCUMENTATION

- docs: the `docker run` command in the README and the Docker page, and `docker-compose.yml`, publish the admin port 8207 on `127.0.0.1` only. The admin server serves the health checks and the metrics without authentication. Do not expose port 8207 to the public. The image does not change (#184)
- docs: the Docker page documents `make docker` and `make docker-openshift` (#184)

BUILD

- ci: the Go workflow has a new "Docker (OpenShift)" job. It builds the OpenShift image, starts it, and runs the tests in `test/integration` against it (#184)
- deps: update `github.com/moov-io/base` to v0.69.1 (#188)
- build: add `make check-xsd` (`scripts/xsdcheck`). It downloads each file in `data/xsd/SHA256SUMS` from the FinCEN schema URL and fails when a file is different from the bundled file, or when an official file refers to a file that is not in the bundle. The new FinCEN Schema Check workflow runs it each week, on manual start, and on pull requests that change the check or `data/xsd`. `data/xsd/README.md` tells how to update the bundle (#187)

## v0.6.3 (Released 2026-12-14)

FIXES

- fix(cmd): `fincen summary` exits with 1 when a file cannot be read or is not a report, and when a parsed file does not have a known form type. Before, it exited with 0. It still summarizes the other files (#182)

DOCUMENTATION

- docs: the README Command Line section documents `go install github.com/moov-io/fincen/cmd/fincen@v0.6.2` and the `fincen-cli-*` release assets. It also documents the exit codes: 0 for success or help, 1 for an error, and 2 for an incorrect flag (#182)
- cmd: the help text of `fincen` lists the flags and the exit codes, and writes the flags to stdout. The help text of `fincen reformat` tells that the XML output of a batch file does not have the root `SeqNum` attribute. The help text uses "FinCEN". The message "Trying to summary file anyway..." is removed (#182)

BUILD

- ci: add integration tests in `test/integration`. The tests send the files in `data/samples` to `/validator` and `/reformat` on a running server, and check `/ping`, the admin `/live` endpoint, `xsd=true`, and the error status codes. `make test-integration` builds the image `moov/fincen:dev` from the checkout and runs the tests against it. The Go workflow has a new Integration job that runs these tests (#181)

## v0.6.2 (Released 2026-12-09)

FIXES

- fix(batch): do not write `TotalAmount="0"` on the root element of an acknowledgement file. FinCEN acknowledgement files do not have this attribute (#169)
- fix(cmd): `fincen reformat` with flags but no file caused a panic. It now shows the usage and exits with 1, the same as `validate` (#170)

DOCUMENTATION

- docs: `/validator` and `/reformat` accept FinCEN XML acknowledgement files. The README, the Docker page, and `openapi.yaml` tell this. `openapi.yaml` shows a batch file and an acknowledgement file as request examples, and the `/reformat` output for each file. The `/reformat` XML response has the `application/xml` content type, not `application/octet-stream` (#169)
- docs: each report page has runnable examples (#177)
- docs: the XML output of `reformat` does not have the root `SeqNum` attribute of a batch file. JSON output keeps the root `SeqNum` value. The docs tell this now (#174)

BUILD

- build: release builds set `Version` from the git tag. You do not need to change version.go for a release. A `go build` without `-ldflags` shows `dev`. When `VERSION` is not set, `make` builds use the nearest git tag, or `dev` when there is no tag (#168)
- ci: Dependabot updates the GitHub Actions. Renovate updates the other dependencies (#171)
- chore: remove the deprecated `PreferServerCipherSuites` TLS setting from the HTTP server. Go ignores this setting, so the behavior does not change (#178)
- test: add tests for the `fincen` commands, flags, and exit codes (#170)

## v0.6.1 (Released 2026-12-02)

BUILD

- Set `Version` in version.go to v0.6.1. In v0.6.0, version.go still had v0.5.0, so the release build used the wrong version for its Docker images and binaries. This release replaces v0.6.0.

## v0.6.0 (Released 2026-12-02)

ADDITIONS

- feat: add optional validation against the official FinCEN batch schemas. Use the new package `pkg/schema` in Go, `fincen validate -xsd` on the command line, or `xsd=true` on the HTTP `/validator` endpoint. The schema files in `data/xsd` are bundled with the module, so validation does not use the network or `xmllint`. The default `Validate()`, `/validator`, and `fincen validate` do not change (#166)

IMPROVEMENTS

- data: rewrite the `data/samples/*_batch.xml` files in the official format (`fc2` prefix, `FormTypeCode` first, schema element order, the root attributes of each form). Each sample validates against the official batch schema for its form. Add tests for this (#64)
- examples: the `examples/*_write` programs write files that pass the official schema validation. The Form 8300 example adds `ActivityAssociation`, and the SAR example adds `ActivityNarrativeInformation`. Tests validate the output of each program (#64)

FIXES

- fix(batch): write only the root attributes that the official batch schema of the form allows, and write all of them, also when the value is 0. DOEP and FBAR files do not have `TotalAmount`. FBAR files have `PartyCount`, `AccountCount`, `JointlyOwnedOwnerCount`, `NoFIOwnerCount`, and `ConsolidatedOwnerCount` (#64)
- fix(batch): count the FBAR parties in each `Account` element. `PartyCount` counts type 41, `JointlyOwnedOwnerCount` counts type 42, `NoFIOwnerCount` counts type 43, and `ConsolidatedOwnerCount` counts type 44. `AccountCount` counts the accounts of all activities, and `GenerateAttrs()` sets it (#64)

UPGRADE NOTES

- `Validate()` on an FBAR batch now compares `PartyCount`, `AccountCount`, `JointlyOwnedOwnerCount`, `NoFIOwnerCount`, and `ConsolidatedOwnerCount` with the parties and accounts in the file, as the FinCEN user guide tells. If you set these values yourself, call `GenerateAttrs()` before you write the file.

BUILD

- Update the Go dependencies to their latest versions, including moov-io/base v0.68.4

## v0.5.0 (Released 2026-11-30)

BREAKING CHANGES

- fix(service): `/validator` and `/reformat` return `400 Bad Request` when the file is not an XML or JSON batch report, and `422 Unprocessable Entity` when the file does not pass validation. Version v0.4.0 and earlier returned `501 Not Implemented` for these errors (#162)

UPGRADE NOTES

- If your HTTP client checks for status `501`, change it to check for `400` and `422`. The JSON error body (`{"error":"..."}`) does not change.

IMPROVEMENTS

- data: replace the bundled XSD files with the official FinCEN BSA XML 2.0 files. Add `BSA_XML_2.0.xsd`, `FinCENReferenceCodes.xsd`, the IC-ISM schemas, an XML catalog for offline validation, and checksums (#160)
- docs: link the current FinCEN user guides and schema files (#163)

BUILD

- Update dependencies, including github.com/moov-io/base to v0.68.3 (#159)

## v0.4.0 (Released 2026-11-23)

This is the first release from master since v0.3.5. Do not use or pin v0.3.6. The v0.3.6 tag is not on master, and it panics when an `Activity` has no `TotalAmount`. Pin v0.4.0 or later.

IMPROVEMENTS

- fix: `TotalAmount` does not panic when an `Activity` element is empty (CTR, 8300, and SAR) (#111)
- fix: `Marshal` does not panic on types that implement `xml.Marshaler`; add fuzz tests (#110)
- fix: batch attaches activities together correctly (#73)
- fix(batch): keep computed totals when attributes are validated, so a wrong `TotalAmount` or `PartyCount` is rejected (#130)
- fix(batch): write `float64` amounts without scientific notation (#90)
- fix(batch): write the required SARX `ActivityAttachmentCount` and `AttachmentCount` attributes, also when the value is zero (#153)
- fix(batch): emit official `xsi:schemaLocation` values for all five form types (#158)
- fix: return an error instead of a panic from the marshaler
- feat(currency_transaction): accept the cash-out codes for activity detail type codes (#87)
- feat(suspicious_activity): accept EIN, TIN, and FIN `PartyIdentificationTypeCode` values for parties 30 and 34 (#108)
- fix(cmd/fincen): write progress messages to stderr, so stdout has only the report output (#154)
- fix(service): set the correct `Content-Type` on `/reformat` responses (#154)
- docs: fix the HTTP examples, links, and Go library snippets; the example programs report errors (#155)

BUILD

- build: Go 1.26 or later is required
- build: release assets include the CLI binaries (`fincen-cli-linux-amd64`, `fincen-cli-darwin-amd64`, `fincen-cli.exe`) next to the server binaries (`fincen-<os>-amd64`, `fincen.exe`) (#154)
- build: add `docker-compose.yml` for `make test-integration`; fix `go vet` and service tests that did not stop (#154)
- build: push Docker images only from official moov-io releases (#121)
- build: the web UI moved from the Docker image to the docs site
- ci: add scheduled fuzz tests, CodeQL, and zizmor checks
- Update dependencies, including github.com/moov-io/base to v0.68.2

## v0.3.6 (Released 2023-07-11)

IMPROVEMENTS

- fix: batch isn't attaching activites together

BUILD

- fix(deps): update module github.com/moov-io/base to v0.45.0
- fix(deps): update module github.com/stretchr/testify to v1.8.4

## v0.3.5 (Released 2023-02-27)

IMPROVEMENTS

- fix: failing fincen integration with AssetsTable, should be Assets

BUILD

- build: fixup ports in docs and Dockerfiles
- chore(deps): update golang docker tag to v1.20
- fix(deps): update module github.com/moov-io/base to v0.39.0
- fix(deps): update module github.com/stretchr/testify to v1.8.2

## v0.3.4 (Released 2022-11-28)

IMPROVEMENTS

- fix: fincen needs the order of party account association to have party account association type code ahead of the party

## v0.3.3 (Released 2022-11-16)

IMPROVEMENTS

- fix: set/require correct PartyIdentificationTypeCode for SAR

BUILD

- fix(deps): update module github.com/moov-io/base to v0.36.2

## v0.3.2 (Released 2022-11-10)

IMPROVEMENTS

- fix: splitting indicator type

## v0.3.1 (Released 2022-11-09)

IMPROVEMENTS

- fix: fixing xml namespace prefix of EFilingBatchXML

## v0.3.0 (Released 2022-11-09)

IMPROVEMENTS

- feat: fixing fc to fc2 for formTypeCode and adding empty indicator for currency  transactions

## v0.2.9 (Released 2022-11-09)

IMPROVEMENTS

- fix: modified namespace prefix of form type code

BUILD

- fix(deps): removed module github.com/antihax/optional
- fix(deps): removed module golang.org/x/oauth2
- fix(deps): removed module google.golang.org/appengine
- fix(deps): removed module golang.org/x/net

## v0.2.6 (Released 2022-10-28)

IMPROVEMENTS

- fix: use specified xsi:schemaLocation attributes

## v0.2.5 (Released 2022-10-26)

IMPROVEMENTS

- fix: modified unique suquence number checker and samples
- fix: updated logic for generating sequence numbers

BUILD

- fix(deps): update module github.com/moov-io/base to v0.36.1
- fix(deps): update module github.com/stretchr/testify to v1.8.1
- fix(deps): update module golang.org/x/oauth2 to v0.1.0

## v0.2.4 (Released 2022-10-17)

IMPROVEMENTS

- docs: adding simple go usage page
- fix: update Dockerfile with config

BUILD

- fix(deps): update module github.com/moov-io/base to v0.36.0
- fix(deps): update golang.org/x/oauth2 digest to 6fdb5e3

## v0.2.0 (Released 2022-09-26)

IMPROVEMENTS

- Add `webui` interface for parsing and converting files

## v0.1.0 (Released 2022-09-13)

Initial release! Let us know how moov-io/fincen is working for you!
