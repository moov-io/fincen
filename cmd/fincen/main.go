// Copyright 2022 The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/moov-io/fincen"
)

var (
	programName = filepath.Base(os.Args[0])
	summaryCmd  = "summary"
	validateCmd = "validate"
	reformatCmd = "reformat"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run executes the command line in args (without the program name) and
// returns the process exit code.
func run(args []string, stdout, stderr io.Writer) int {
	mainFlags := flag.NewFlagSet(programName, flag.ContinueOnError)
	mainFlags.SetOutput(stderr)
	versionFlag := mainFlags.Bool("version", false, "show version")

	mainFlags.Usage = func() {
		fmt.Fprintf(stdout, "Work seamlessly with FinCEN BSA forms from the command line.\n\nUsage:\n  %s <command> [flags]\n\n", programName)
		fmt.Fprintf(stdout, "Available commands:\n")
		fmt.Fprintf(stdout, "  %s: display form summary\n", summaryCmd)
		fmt.Fprintf(stdout, "  %s: validate financial report form\n", validateCmd)
		fmt.Fprintf(stdout, "  %s: reformat financial report form\n", reformatCmd)
		fmt.Fprintf(stdout, "\nFlags:\n")
		printDefaults(mainFlags, stdout)
		fmt.Fprintf(stdout, "\n")
		printExitCodes(stdout)
	}

	summaryCommand := flag.NewFlagSet(summaryCmd, flag.ContinueOnError)
	summaryCommand.SetOutput(stderr)
	summaryCommand.Usage = func() {
		fmt.Fprintf(stdout, "Display financial report form summary.\n\nUsage:\n  %s %s <files>\n\n", programName, summaryCmd)
		printExitCodes(stdout)
	}

	validateCommand := flag.NewFlagSet(validateCmd, flag.ContinueOnError)
	validateCommand.SetOutput(stderr)
	validateCommand.Usage = func() {
		fmt.Fprintf(stdout, "Validate financial report form.\n\nUsage:\n  %s %s [flags] <file>\n\n", programName, validateCmd)
		fmt.Fprintf(stdout, "Flags:\n")
		printDefaults(validateCommand, stdout)
		fmt.Fprintf(stdout, "\n")
		printExitCodes(stdout)
	}

	reformatCommand := flag.NewFlagSet(reformatCmd, flag.ContinueOnError)
	reformatCommand.SetOutput(stderr)
	reformatCommand.Usage = func() {
		fmt.Fprintf(stdout, "Reformat financial report form.\n\nUsage:\n  %s %s [flags] <file>\n\n", programName, reformatCmd)
		fmt.Fprintf(stdout, "Flags:\n")
		printDefaults(reformatCommand, stdout)
		fmt.Fprintf(stdout, "\nThe XML output of a batch file does not have the root SeqNum attribute.\nThe JSON output keeps the root SeqNum value.\n\n")
		printExitCodes(stdout)
	}

	validateXSD := validateCommand.Bool("xsd", false, "also validate an XML batch file against the official FinCEN batch schema")

	generateAttrs := reformatCommand.Bool("generate-attrs", false, "regenerate batch attributes")
	formatType := reformatCommand.String("format", "xml", "output format, xml or json")

	if err := mainFlags.Parse(args); err != nil {
		return flagExitCode(err)
	}

	if *versionFlag {
		fmt.Fprintf(stdout, "Version: %s\n\n", fincen.GetVersion())
		return 0
	}

	if len(args) < 1 {
		mainFlags.Usage()
		return 1
	}

	command := mainFlags.Arg(0)

	switch command {
	case summaryCmd:
		inputArgs := args[1:]
		if len(inputArgs) == 0 {
			summaryCommand.Usage()
			return 1
		}

		if err := summaryCommand.Parse(inputArgs); err != nil {
			return flagExitCode(err)
		}

		err := Summary(summaryCommand.Args(), stdout, stderr)
		if err != nil {
			fmt.Fprintf(stderr, "Error summarizing form files: %s\n", err)
			return 1
		}

	case validateCmd:
		inputArgs := args[1:]
		if len(inputArgs) == 0 {
			validateCommand.Usage()
			return 1
		}

		if err := validateCommand.Parse(inputArgs); err != nil {
			return flagExitCode(err)
		}

		if validateCommand.NArg() == 0 {
			validateCommand.Usage()
			return 1
		}

		err := Validate(validateCommand.Args(), *validateXSD, stderr)
		if err != nil {
			fmt.Fprintf(stderr, "Error validating file: %s\n", err)
			return 1
		}
		fmt.Fprintf(stdout, "Valid report file: %s\n", validateCommand.Arg(0))

	case reformatCmd:
		inputArgs := args[1:]
		if len(inputArgs) == 0 {
			reformatCommand.Usage()
			return 1
		}

		if err := reformatCommand.Parse(inputArgs); err != nil {
			return flagExitCode(err)
		}

		if reformatCommand.NArg() == 0 {
			reformatCommand.Usage()
			return 1
		}

		buf, err := Reformat(reformatCommand.Args(), *generateAttrs, *formatType, stderr)
		if err != nil {
			fmt.Fprintf(stderr, "Failed formatting file: %s\n", err)
			return 1
		}
		fmt.Fprintf(stdout, "%s\n", string(buf))

	default:
		fmt.Fprintf(stderr, "Unknown command: %s\n\n", command)
		mainFlags.Usage()
		return 1
	}

	commands := []*flag.FlagSet{summaryCommand, validateCommand, reformatCommand}
	for _, cmd := range commands {
		if cmd.Parsed() {
			files := cmd.Args()
			if len(files) == 0 {
				cmd.Usage()
				return 1
			}
		}
	}

	return 0
}

// printDefaults writes the flags of fs to w. The flag package writes its
// error messages to the output of fs, which is stderr.
func printDefaults(fs *flag.FlagSet, w io.Writer) {
	out := fs.Output()
	fs.SetOutput(w)
	fs.PrintDefaults()
	fs.SetOutput(out)
}

// printExitCodes writes the exit codes of the command to w.
func printExitCodes(w io.Writer) {
	fmt.Fprintf(w, "Exit codes:\n")
	fmt.Fprintf(w, "  0: success, or help was requested\n")
	fmt.Fprintf(w, "  1: error\n")
	fmt.Fprintf(w, "  2: incorrect flag\n\n")
}

// flagExitCode keeps the exit codes of flag.ExitOnError: 0 for -h or -help,
// and 2 for a flag that is not correct.
func flagExitCode(err error) int {
	if errors.Is(err, flag.ErrHelp) {
		return 0
	}
	return 2
}
