// Copyright 2022 The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

package main

import (
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/moov-io/fincen/pkg/batch"
	"github.com/moov-io/fincen/pkg/schema"
)

func Reformat(paths []string, generate bool, newType string, stderr io.Writer) ([]byte, error) {
	fmt.Fprintf(stderr, "\nFormatting report file...\n")
	r, err := batch.CreateReportWithFile(paths[0])
	if err != nil {
		fmt.Fprintf(stderr, "Failed to create report from file: %v\n", err)
		return nil, err
	}

	if generate {
		err = r.GenerateAttrs()
		if err != nil {
			fmt.Fprintf(stderr, "Failed to generate report attributes: %v\n", err)
			return nil, err
		}
		err = r.GenerateSeqNumbers()
		if err != nil {
			fmt.Fprintf(stderr, "Failed to generate sequence numbers: %v\n", err)
			return nil, err
		}
	}

	if strings.ToLower(newType) == "json" {
		return json.MarshalIndent(r, "", "  ")
	}

	return xml.MarshalIndent(r, "", "  ")
}

// Validate runs the field and attribute checks on the file. When useXSD is true,
// it also validates the file against the official FinCEN batch schema.
func Validate(paths []string, useXSD bool, stderr io.Writer) error {
	fmt.Fprintf(stderr, "\nValidating report file...\n")
	raw, err := os.ReadFile(paths[0])
	if err != nil {
		return fmt.Errorf("opening file %s: %w", paths[0], err)
	}

	r, err := batch.CreateReportWithBuffer(raw)
	if err != nil {
		fmt.Fprintf(stderr, "Failed to create report from file: %v\n", err)
		return fmt.Errorf("unable to parse file: %w", err)
	}

	err = r.Validate()
	if !useXSD {
		return err
	}

	fmt.Fprintf(stderr, "Validating against the official FinCEN batch schema...\n")
	return errors.Join(err, schema.Validate(raw))
}

// Summary writes a summary of each file. It continues with the next file when
// a file cannot be read, and returns an error when one or more files failed.
func Summary(paths []string, stdout, stderr io.Writer) error {
	fmt.Fprintf(stdout, "\n")
	var errs []error
	for _, path := range paths {
		fmt.Fprintf(stdout, "%s\n", path)
		if err := summaryForm(path, stdout, stderr); err != nil {
			errs = append(errs, err)
		}
		fmt.Fprintf(stdout, "\n")
	}

	return errors.Join(errs...)
}

func summaryForm(path string, stdout, stderr io.Writer) error {

	r, err := batch.CreateReportWithFile(path)
	if err != nil {
		// CreateReportWithFile names the path only when the file cannot be opened.
		var pathErr *os.PathError
		if !errors.As(err, &pathErr) {
			err = fmt.Errorf("%s: %w", path, err)
		}
		fmt.Fprintf(stderr, "Failed to create report from file: %v\n", err)
		return err
	}

	if r.StatusCode == "A" {
		fmt.Fprintf(stdout, "Acknowledgement\n")
		if r.EFilingSubmissionXML != nil {
			for _, act := range r.EFilingSubmissionXML.EFilingActivityXML {
				fmt.Fprintf(stdout, "BSAID\t: %s\n", act.BSAID)
				for _, actErr := range act.EFilingActivityErrorXML {
					if actErr.ErrorTypeCode != nil {
						fmt.Fprintf(stdout, "ErrorTypeCode\t: %s\n", *actErr.ErrorTypeCode)
					}
					if actErr.ErrorLevelText != nil {
						fmt.Fprintf(stdout, "ErrorLevelText\t: %s\n", *actErr.ErrorLevelText)
					}
					if actErr.ErrorText != nil {
						fmt.Fprintf(stdout, "ErrorText\t: %s\n", *actErr.ErrorText)
					}
					if actErr.ErrorElementNameText != nil {
						fmt.Fprintf(stdout, "ErrorElementNameText\t: %s\n", *actErr.ErrorElementNameText)
					}
				}
			}
		}
	} else {
		switch r.FormTypeCode {
		case "8300X":
			fmt.Fprintf(stdout, "Report of Cash Payments Over $10,000 Received\n")
			fmt.Fprintf(stdout, "ActivityCount\t: %v\n", r.ActivityCount)
			fmt.Fprintf(stdout, "TotalAmount\t: %v\n", r.TotalAmount)
			fmt.Fprintf(stdout, "PartyCount\t: %v\n", r.PartyCount)
		case "CTRX":
			fmt.Fprintf(stdout, "FinCEN Currency Transaction Report\n")
			fmt.Fprintf(stdout, "ActivityCount\t: %v\n", r.ActivityCount)
			fmt.Fprintf(stdout, "TotalAmount\t: %v\n", r.TotalAmount)
			fmt.Fprintf(stdout, "PartyCount\t: %v\n", r.PartyCount)
		case "DOEPX":
			fmt.Fprintf(stdout, "FinCEN Designation of Exempt Person\n")
			fmt.Fprintf(stdout, "ActivityCount\t: %v\n", r.ActivityCount)
			fmt.Fprintf(stdout, "PartyCount\t: %v\n", r.PartyCount)
		case "FBARX":
			fmt.Fprintf(stdout, "FinCEN Report of Foreign Bank and Financial Accounts\n")
			fmt.Fprintf(stdout, "ActivityCount\t: %v\n", r.ActivityCount)
			fmt.Fprintf(stdout, "AccountCount\t: %v\n", r.AccountCount)
			fmt.Fprintf(stdout, "JointlyOwnedOwnerCount\t: %v\n", r.JointlyOwnedOwnerCount)
			fmt.Fprintf(stdout, "NoFIOwnerCount\t: %v\n", r.NoFIOwnerCount)
			fmt.Fprintf(stdout, "ConsolidatedOwnerCount\t: %v\n", r.ConsolidatedOwnerCount)
		case "SARX":
			fmt.Fprintf(stdout, "FinCEN Suspicious Activity Report\n")
			fmt.Fprintf(stdout, "ActivityCount\t: %v\n", r.ActivityCount)
			fmt.Fprintf(stdout, "TotalAmount\t: %v\n", r.TotalAmount)
			fmt.Fprintf(stdout, "PartyCount\t: %v\n", r.PartyCount)
			fmt.Fprintf(stdout, "ActivityAttachmentCount\t: %v\n", r.ActivityAttachmentCount)
			fmt.Fprintf(stdout, "AttachmentCount\t: %v\n", r.AttachmentCount)
		default:
			fmt.Fprintf(stdout, "Invalid form type code\n")
			return fmt.Errorf("%s: invalid form type code", path)
		}
	}

	return nil
}
