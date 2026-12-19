[![Moov Banner Logo](https://user-images.githubusercontent.com/20115216/104214617-885b3c80-53ec-11eb-8ce0-9fc745fb5bfc.png)](https://github.com/moov-io)

<p align="center">
  <a href="https://moov-io.github.io/fincen/">Project Documentation</a>
  ·
  <a href="https://moov-io.github.io/fincen/api/#get-/ping">API Endpoints</a>
  ·
  <a href="https://slack.moov.io/">Community</a>
  ·
  <a href="https://moov.io/blog/">Blog</a>
  <br>
  <br>
</p>

[![GoDoc](https://pkg.go.dev/badge/github.com/moov-io/fincen.svg)](https://pkg.go.dev/github.com/moov-io/fincen)
[![Build Status](https://github.com/moov-io/fincen/workflows/Go/badge.svg)](https://github.com/moov-io/fincen/actions)
[![Coverage Status](https://codecov.io/gh/moov-io/fincen/branch/master/graph/badge.svg)](https://codecov.io/gh/moov-io/fincen)
[![Go Report Card](https://goreportcard.com/badge/github.com/moov-io/fincen)](https://goreportcard.com/report/github.com/moov-io/fincen)
[![Repo Size](https://img.shields.io/github/languages/code-size/moov-io/fincen?label=project%20size)](https://github.com/moov-io/fincen)
[![Apache 2 License](https://img.shields.io/badge/license-Apache2-blue.svg)](https://raw.githubusercontent.com/moov-io/fincen/master/LICENSE)
[![Docker Pulls](https://img.shields.io/docker/pulls/moov/fincen)](https://hub.docker.com/r/moov/fincen)
[![GitHub Stars](https://img.shields.io/github/stars/moov-io/fincen)](https://github.com/moov-io/fincen)
[![Twitter](https://img.shields.io/twitter/follow/moov?style=social)](https://twitter.com/moov?lang=en)

# fincen
Moov's mission is to give developers an easy way to create and integrate bank processing into their own software products. Our open source projects are each focused on solving a single responsibility in financial services and designed around performance, scalability, and ease of use.

Moov's fincen project implements a reader, writer, and validator for Fincen BSA forms in an HTTP server and Go library.

Fincen (Financial Crimes Enforcement Network) BSA data transmission methods for the BSA E-Filing System.

A go library for reading and writing Fincen BSA forms. It is capable of generating, validating, and batching submissions.

The HTTP server is available in a Docker image and the Go package github.com/moov-io/fincen is available.


## Table of contents

- [Project status](#project-status)
- [Supported Forms](#supported-forms)
- [Usage](#usage)
    - As an API
        - [Docker](#docker)
        - [Google Cloud](#google-cloud-run)
        - [HTTP API](https://moov-io.github.io/fincen/usage-docker/)
    - [As a Go module](#go-library)
      - [Build report form](#build-report-form)
    - [As a command line tool](#command-line)
    - [As an in-browser parser](#in-browser-fincen-form-parser)
- [Learn About Fincen](#learn-about-fincen)
- [FAQ](#faq)
- [Getting help](#getting-help)
- [Supported and tested platforms](#supported-and-tested-platforms)
- [Contributing](#contributing)
- [License](#license)

## Project status

The project is Fincen which is a financial reporting for the United States.

There are many forms that are required in this project. **Now implemented XML forms only in following link**.
(Non XML form will implement in another sub project)
https://bsaefiling.fincen.gov/filing-information

The final phase of the project will be a service that collects fillings and then on a scheduled time will batch the fillings and submit them electronically.
https://bsaefiling.fincen.gov/SDTM

## Supported Forms

- FinCEN Currency Transaction Report (FinCEN Report 112)
- FinCEN Designation of Exempt Person (FinCEN Report 110)
- FinCEN Suspicious Activity Report (FinCEN Report 111)
- Report of Foreign Bank and Financial Accounts (FinCEN Report 114)
- Report of Cash Payments Over $10,000 Received in a Trade or Business (FinCEN Form 8300)

## Usage
The Fincen project implements an HTTP server and [Go library](https://pkg.go.dev/github.com/moov-io/fincen) for creating and modifying Fincen BSA forms.

### Docker

We publish a [public Docker image `moov/fincen`](https://hub.docker.com/r/moov/fincen/tags) on Docker Hub with every tagged release of Fincen.
<!--
We also have Docker images for [OpenShift](https://quay.io/repository/moov/fincen?tab=tags) published as `quay.io/moov/fincen`.
-->

Pull & start the Docker image:
```
docker pull moov/fincen:latest
docker run -p 8206:8206 -p 127.0.0.1:8207:8207 moov/fincen:latest
```

The HTTP server listens on `:8206`. The admin server (health probes and metrics) listens on `:8207`. The command above publishes the admin port on `127.0.0.1` only. Do not expose port 8207 to the public. The `/validator` and `/reformat` endpoints accept `multipart/form-data` with a file field named `input`.

Validate a file on the HTTP server:
```
curl -F "input=@./data/samples/ctr_batch.xml" http://localhost:8206/validator
```
```
{"status":"valid file"}
```

The same command works with the `sar_batch.xml`, `doep_batch.xml`, `fbar_batch.xml`, and `8300_batch.xml` samples.

Reformat the file with generated attributes. Attributes are regenerated only when you send `generate_attrs=true`. You can also send `format=json` for JSON output. `/validator` accepts `disable_attrs=true` to skip attribute checks.

Send `xsd=true` to `/validator` to also validate the file against the official FinCEN batch schema for its form type. The schema files are bundled with the server, so this check does not use the network. Schema validation is off by default. It applies to XML batch files only, not to JSON files or acknowledgement files.

```
curl -F "input=@./data/samples/ctr_batch.xml" -F "xsd=true" http://localhost:8206/validator
```
```
{"status":"valid file"}
```

When the file does not pass schema validation, the response has an `xsd_errors` list:

```
{"error":"official schema validation failed: line 2: /fc2:EFilingBatchXML: required attribute PartyCount is missing","xsd_errors":[{"line":2,"path":"/fc2:EFilingBatchXML","message":"required attribute PartyCount is missing"}]}
```

A `valid file` response, with or without `xsd=true`, does not mean that FinCEN will accept the file. The BSA E-Filing System also applies business rules that this server does not check.

```
curl -F "input=@./data/samples/ctr_batch.xml" -F "generate_attrs=true" http://localhost:8206/reformat
```
```
<fc2:EFilingBatchXML TotalAmount="47000" PartyCount="6" ActivityCount="1" xsi:schemaLocation="www.fincen.gov/base https://www.fincen.gov/system/files/schema/base/EFL_CTRXBatchSchema.xsd" xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xmlns:fc2="www.fincen.gov/base">
  <fc2:FormTypeCode>CTRX</fc2:FormTypeCode>
  <fc2:Activity SeqNum="1">
    ...
```

The XML output of `/reformat` does not have a `SeqNum` attribute on the root `EFilingBatchXML` element of a batch file. The official FinCEN batch schemas do not allow this attribute, so `/reformat` removes it when the input file has it. The `SeqNum` attributes on the elements in the file do not change. With `format=json`, the output keeps the root `SeqNum` value of the input file. Acknowledgement files keep the root `SeqNum` attribute.

The `/validator` and `/reformat` endpoints return these HTTP status codes:

| Status | Meaning |
|--------|---------|
| `200` | The file is valid (`/validator`), or the reformatted report is in the response body (`/reformat`). |
| `400` | The request is not `multipart/form-data`, the `input` field is missing, or the file is not an XML or JSON batch report. With `xsd=true`, the file is a JSON file or an acknowledgement file. |
| `413` | The request body is larger than the upload limit. The default limit is 32 MiB (33554432 bytes). The server does not read the remaining part of the body. See [Upload size limit](#upload-size-limit). |
| `422` | The file was read, but it does not pass validation. The `error` field shows the problem, for example `{"error":"The TotalAmount has invalid value"}`. With `xsd=true`, the `xsd_errors` field shows each schema error. |

Version v0.4.0 and earlier returned `501` for files that could not be read and for files that did not pass validation.

#### Upload size limit

The `/validator` and `/reformat` endpoints do not accept a request body that is larger than 32 MiB (33554432 bytes). For a larger body, the server returns `413` with an `error` field, for example `{"error":"request body is larger than the limit of 33554432 bytes"}`. The limit applies to the full `multipart/form-data` body. This body includes the file, the other form fields, and the multipart headers.

To change the limit, set the `FINCEN_MAX_UPLOAD_BYTES` environment variable to a number of bytes:

```
docker run -p 8206:8206 -p 127.0.0.1:8207:8207 -e FINCEN_MAX_UPLOAD_BYTES=67108864 moov/fincen:latest
```

You can also set `Fincen.Uploads.MaxBytes` in the config file that `APP_CONFIG` points to. The environment variable has priority over the config file. When `Fincen.Uploads.MaxBytes` is 0, the server uses the default limit. The server does not start when `Fincen.Uploads.MaxBytes` is a negative number, or when `FINCEN_MAX_UPLOAD_BYTES` is not a positive number.

The upload size limit and `FINCEN_MAX_UPLOAD_BYTES` are not in release `v0.6.4`. They are on `master` and will be in the next release after `v0.6.4`.

#### Acknowledgement files

The `/validator` and `/reformat` endpoints also accept the XML acknowledgement files that the BSA E-Filing System sends back after you submit a batch file. The `data/samples/*_acknowledgement.xml` files are examples. For an acknowledgement file, `/validator` checks the fields of the file. `/reformat` writes the acknowledgement file without the `fc2` namespace prefix, the same as FinCEN sends it.

```
curl -F "input=@./data/samples/ctr_acknowledgement.xml" http://localhost:8206/validator
```
```
{"status":"valid file"}
```

### Google Cloud Run

To get started in a hosted environment you can deploy this project to the Google Cloud Platform.

From your [Google Cloud dashboard](https://console.cloud.google.com/home/dashboard) create a new project and call it:
```
moov-fincen-demo
```

Enable the [Container Registry](https://cloud.google.com/container-registry) API for your project and associate a [billing account](https://cloud.google.com/billing/docs/how-to/manage-billing-account) if needed. Then, open the Cloud Shell terminal and run the following Docker commands, substituting your unique project ID:

```
docker pull moov/fincen
docker tag moov/fincen gcr.io/<PROJECT-ID>/fincen
docker push gcr.io/<PROJECT-ID>/fincen
```

Deploy the container to Cloud Run:
```
gcloud run deploy --image gcr.io/<PROJECT-ID>/fincen --port 8206
```

Select your target platform to `1`, service name to `fincen`, and region to the one closest to you (enable Google API service if a prompt appears). Upon a successful build you will be given a URL where the API has been deployed:

```
https://YOUR-FINCEN-APP-URL.a.run.app
```

Now you can check that the service is running:
```
curl https://YOUR-FINCEN-APP-URL.a.run.app/ping
```
You should get this response:
```
PONG
```

The HTTP API provides `/ping`, `/validator`, and `/reformat`. There is no `/files` endpoint.

### Go library

This project uses [Go Modules](https://go.dev/blog/using-go-modules) and Go 1.26 or newer. See [Golang's install instructions](https://golang.org/doc/install) for help setting up Go. You can download the source code and we offer [tagged and released versions](https://github.com/moov-io/fincen/releases/latest) as well. We highly recommend you use a tagged release for production. The latest release is `v0.6.4`. To use this release, run `go get github.com/moov-io/fincen@v0.6.4`. `master` also has validation fixes that are not in `v0.6.4` (see the unreleased section of the [CHANGELOG](https://github.com/moov-io/fincen/blob/master/CHANGELOG.md)).

```
git clone https://github.com/moov-io/fincen.git

go get github.com/moov-io/fincen
```
The package [`github.com/moov-io/fincen`](https://pkg.go.dev/github.com/moov-io/fincen) offers a Go-based Fincen file reader and writer.

### Build report form

Create a batch with `batch.NewReport` and a form constant:

| Constant | Form type |
| --- | --- |
| `fincen.Report112` | CTRX (Currency Transaction Report) |
| `fincen.Report111` | SARX (Suspicious Activity Report) |
| `fincen.Report110` | DOEPX (Designation of Exempt Person) |
| `fincen.Report114` | FBARX (Foreign Bank and Financial Accounts) |
| `fincen.Form8300` | 8300X (Cash Payments Over $10,000) |
| `fincen.ReportSubmission` | SUBMISSION (acknowledgement) |

Generate attributes, then generate sequence numbers, then validate. `Validate()` fails when counts are stale. `Validate()` checks the library's field and attribute rules only. It does not validate a document against the official FinCEN XSD files in [`data/xsd`](data/xsd/README.md). A successful `Validate()` result (or an HTTP `/validator` response of `valid file`) does not mean that FinCEN would accept the file.

To also validate an XML batch file against the official FinCEN batch schema for its form type, use the optional package [`github.com/moov-io/fincen/pkg/schema`](https://pkg.go.dev/github.com/moov-io/fincen/pkg/schema). The schema files are bundled with the module, so this check does not use the network. A file that passes both checks can still be rejected by FinCEN, because the BSA E-Filing System also applies business rules.

```go
if err := schema.Validate(xmlBytes); err != nil {
    // err is a schema.Errors value with one schema.Issue (line, path, message) for each problem.
    log.Fatal(err)
}
```

A complete CTR example is in [`examples/currency_transaction_write`](examples/currency_transaction_write). Run examples from the repository root:

```
go run ./examples/currency_transaction_write
go run ./examples/currency_transaction_read
```

```go
package main

import (
    "encoding/xml"
    "fmt"
    "log"

    "github.com/moov-io/fincen"
    "github.com/moov-io/fincen/pkg/batch"
    "github.com/moov-io/fincen/pkg/currency_transaction"
)

func main() {
    report := batch.NewReport(fincen.Report112)
    activity := currency_transaction.NewActivity()
    // Fill activity fields. See examples/currency_transaction_write for a complete CTR.

    if err := report.AppendActivity(activity); err != nil {
        log.Fatal(err)
    }
    if err := report.GenerateAttrs(); err != nil {
        log.Fatal(err)
    }
    if err := report.GenerateSeqNumbers(); err != nil {
        log.Fatal(err)
    }
    if err := report.Validate(); err != nil {
        log.Fatal(err)
    }

    out, err := xml.MarshalIndent(report, "", "  ")
    if err != nil {
        log.Fatal(err)
    }
    fmt.Println(string(out))
}
```

### Command Line

The command-line tool is in `cmd/fincen`. Each [release](https://github.com/moov-io/fincen/releases/latest) publishes the command-line tool and the HTTP server as separate assets:

- Command-line tool: `fincen-cli-linux-amd64`, `fincen-cli-darwin-amd64`, and `fincen-cli.exe`
- HTTP server: `fincen-linux-amd64`, `fincen-darwin-amd64`, and `fincen.exe`

The `fincen-<os>-amd64` assets and `fincen.exe` are the HTTP server, not the command-line tool. Download a `fincen-cli` asset, or install the command-line tool with Go:

```
go install github.com/moov-io/fincen/cmd/fincen@v0.6.4

# or, the latest release:
go install github.com/moov-io/fincen/cmd/fincen@latest

# or, from a clone of this repository:
go build -o bin/fincen ./cmd/fincen
```

The help text lists the commands, the flags, and the exit codes:

```
Work seamlessly with FinCEN BSA forms from the command line.

Usage:
  fincen <command> [flags]

Available commands:
  summary: display form summary
  validate: validate financial report form
  reformat: reformat financial report form

Flags:
  -version
    	show version

Exit codes:
  0: success, or help was requested
  1: error
  2: incorrect flag
```

```
./bin/fincen validate data/samples/ctr_batch.xml
./bin/fincen validate -xsd data/samples/ctr_batch.xml
./bin/fincen reformat -generate-attrs data/samples/ctr_batch.xml
```

The exit code is 0 when the command is successful or when help is requested. The exit code is 1 when an error occurs, for example when a file cannot be read, or when `validate` finds that a report is not valid. `summary` and `reformat` do not validate the report. The exit code is 2 when a flag is not correct. The exit codes and the help text above describe the CLI in this repository. Put the flags before the file. `validate` and `reformat` ignore the arguments that come after the file. `summary` uses each argument as a file path. The CLI of release v0.6.2 is different: `fincen summary` exits with 0 when a file cannot be read, and the help text does not list the exit codes.

`fincen reformat` writes an XML batch file without the root `SeqNum` attribute, the same as `/reformat`. The official FinCEN batch schemas do not allow this attribute. With `-format json`, the output keeps the root `SeqNum` value.

### In-browser Fincen form parser
Using our [in-browser utility](https://moov-io.github.io/fincen/webui/), you can instantly verify and reformat Fincen BSA forms.

## Learn about Fincen
- [About the BSA E-Filing System](https://bsaefiling.fincen.gov/about)
- [Secure Direct Transfer Mode](https://bsaefiling.fincen.gov/SDTM)
- [BSA E-Filing System](https://bsaefiling.fincen.gov/)

### FinCEN XML Schema 2.0 documents

The library follows the FinCEN XML Schema 2.0 user guides (August 2021):

- [FinCEN CTR XML Schema User Guide](https://bsaefiling.fincen.gov/docs/XMLUserGuide_FinCENCTR.pdf) (FinCEN Report 112)
- [FinCEN DOEP XML Schema User Guide](https://bsaefiling.fincen.gov/docs/XMLUserGuide_FinCENDOEP.pdf) (FinCEN Report 110)
- [FinCEN SAR XML Schema User Guide](https://bsaefiling.fincen.gov/docs/XMLUserGuide_FinCENSAR.pdf) (FinCEN Report 111)
- [FinCEN FBAR XML Schema User Guide](https://bsaefiling.fincen.gov/docs/XMLUserGuide_FinCENFBAR.pdf) (FinCEN Report 114)
- [FinCEN Form 8300 XML Schema User Guide](https://bsaefiling.fincen.gov/docs/XMLUserGuide_FinCEN8300.pdf) (FinCEN Form 8300)

Other FinCEN documents for batch filers:

- [XML Schema Guidance: Schema Validation](https://bsaefiling.fincen.gov/docs/XMLSchemaGuidance_SchemaValidation.pdf)
- [XML Batch Testing Procedures](https://bsaefiling.fincen.gov/docs/XML_Batch_Testing_Procedures.pdf)
- [Secure Direct Transfer Mode (SDTM) Requirements](https://bsaefiling.fincen.gov/docs/SDTMRequirements_2019.pdf)

The official batch schemas are at `https://www.fincen.gov/system/files/schema/base/`: [CTR](https://www.fincen.gov/system/files/schema/base/EFL_CTRXBatchSchema.xsd), [DOEP](https://www.fincen.gov/system/files/schema/base/EFL_DOEPXBatchSchema.xsd), [SAR](https://www.fincen.gov/system/files/schema/base/EFL_SARXBatchSchema.xsd), [FBAR](https://www.fincen.gov/system/files/schema/base/EFL_FBARXBatchSchema.xsd), and [8300](https://www.fincen.gov/system/files/schema/base/EFL_8300XBatchSchema.xsd).


## FAQ
<details open="true">
<summary ><b>Is there an in-browser tool?</b></summary>
Yes! You can find our browser utility at https://moov-io.github.io/fincen/webui/.
</details>

## Getting help

channel | info
 ------- | -------
[Project Documentation](https://moov-io.github.io/fincen/) | Our project documentation available online.
Twitter [@moov](https://twitter.com/moov)	| You can follow Moov.io's Twitter feed to get updates on our project(s). You can also tweet us questions or just share blogs or stories.
[GitHub Issue](https://github.com/moov-io/fincen/issues/new) | If you are able to reproduce a problem please open a GitHub Issue under the specific project that caused the error.
[moov-io slack](https://slack.moov.io/) | Join our slack channel to have an interactive discussion about the development of the project.

## Supported and tested platforms

- 64-bit Linux (Ubuntu, Debian), macOS, and Windows

Note: 32-bit platforms have known issues and are not supported.

## Contributing

Yes please! Please review our [Contributing guide](CONTRIBUTING.md) to get started!

This project uses [Go Modules](https://go.dev/blog/using-go-modules) and Go 1.26 or newer. See [Golang's install instructions](https://golang.org/doc/install) for help setting up Go. You can download the source code and we offer [tagged and released versions](https://github.com/moov-io/fincen/releases/latest) as well. We highly recommend you use a tagged release for production. The latest release is `v0.6.4`.
`master` also has validation fixes that are not in `v0.6.4` (see the unreleased section of the [CHANGELOG](https://github.com/moov-io/fincen/blob/master/CHANGELOG.md)).

## License

Apache License 2.0 - See [LICENSE](LICENSE) for details.
