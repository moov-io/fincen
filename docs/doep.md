---
layout: page
title: Designation of Exempt Person (DOEP) - Form 110 | Moov FinCEN
hide_hero: true
show_sidebar: false
menubar: docs-menu
---

# Overview

Designation of Exempt Person (DOEP) - Form 110

# Create a report

Designation of exempt person can create using fincen go library

1. Create a [EFilingBatchXML](https://pkg.go.dev/github.com/moov-io/fincen/pkg/batch#EFilingBatchXML) with `batch.NewReport(fincen.Report110)`.
2. Create available [ActivityType](https://pkg.go.dev/github.com/moov-io/fincen/pkg/exempt_designation#ActivityType) records with `exempt_designation.NewActivity()`.
3. Append created activities into Batch XML report with `batch.AppendActivity(activity)`.
4. Generate batch XML report attributes with `GenerateAttrs()`.
5. Generate sequence numbers with `GenerateSeqNumbers()`.
6. Validate the batch XML report with `Validate()`.
7. Get the XML contents from the batch XML report.

# Create an acknowledgement

FinCEN Designation of Exempt Person XML batch acknowledgement can be created using the fincen Go library

1. Create a [EFilingBatchXML](https://pkg.go.dev/github.com/moov-io/fincen/pkg/batch#EFilingBatchXML) with `batch.NewReport(fincen.ReportSubmission)`.
2. Create a [EFilingSubmissionXML](https://pkg.go.dev/github.com/moov-io/fincen/pkg/batch#EFilingSubmissionXML), and set it as the `EFilingSubmissionXML` field of the batch. `Validate()` fails when the batch does not have this field.
3. Generate batch XML report attributes with `GenerateAttrs()`.
4. Generate sequence numbers with `GenerateSeqNumbers()`. The submission and each activity have the sequence number `0` by default, and `Validate()` rejects duplicate sequence numbers.
5. Validate the batch XML report with `Validate()`.
6. Get the XML contents from the batch XML report.

# Examples

Run the programs from the repository root. The write example builds a report from sample values, validates it and prints the XML. The read example parses `data/samples/doep_batch.xml` and prints it back.

```
go run ./examples/exempt_designation_write
go run ./examples/exempt_designation_read
```

1. [Read](https://github.com/moov-io/fincen/tree/master/examples/exempt_designation_read/main.go)
2. [Write](https://github.com/moov-io/fincen/tree/master/examples/exempt_designation_write/main.go)
3. [Sample batch file](https://github.com/moov-io/fincen/tree/master/data/samples/doep_batch.xml)

## Read, validate and regenerate attributes

This program reads the sample batch file, validates it and writes it back with regenerated attributes. Run it from the repository root.

```go
package main

import (
	"encoding/xml"
	"fmt"
	"log"
	"os"

	"github.com/moov-io/fincen"
	"github.com/moov-io/fincen/pkg/batch"
)

func main() {
	buf, err := os.ReadFile("data/samples/doep_batch.xml")
	if err != nil {
		log.Fatal(err)
	}

	r := batch.NewReport(fincen.Report110)
	if err := xml.Unmarshal(buf, r); err != nil {
		log.Fatal(err)
	}
	if err := r.Validate(); err != nil {
		log.Fatal(err)
	}

	if err := r.GenerateAttrs(); err != nil {
		log.Fatal(err)
	}
	out, err := xml.MarshalIndent(r, "", "  ")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(string(out))
}
```

## Validate over HTTP

Start the server (see [Docker](https://moov-io.github.io/fincen/usage-docker/)) and send the sample file. Add `xsd=true` to also check it against the official FinCEN batch schema.

```
curl -F "input=@./data/samples/doep_batch.xml" -F "xsd=true" http://localhost:8206/validator
```
```
{"status":"valid file"}
```

# Filing

Refer to the [FinCEN.gov website](https://www.fincen.gov/resources/filing-information) for more information.
