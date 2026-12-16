// Copyright 2026 The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

// Command xsdcheck compares the bundled schema files in data/xsd with the files
// that FinCEN publishes.
//
// It downloads each file in data/xsd/SHA256SUMS from the FinCEN schema URL and
// compares its SHA-256 checksum with the checksum in SHA256SUMS. It also reads the
// import, include, and redefine elements of each downloaded file and reports
// relative schema locations that are not in SHA256SUMS. These are new files that
// the bundle must add.
//
// Usage:
//
//	go run ./scripts/xsdcheck [-dir data/xsd] [-base-url https://www.fincen.gov/system/files/schema/base/]
//
// Exit codes: 0 when all files have the status SAME, 1 when a file has a status
// other than SAME (DIFFERENT, ERROR, or NEW), and 2 for an incorrect flag or when
// SHA256SUMS cannot be read.
//
// This command uses the network. The normal "go test ./..." run does not call it.
package main

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/xml"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"path"
	"sort"
	"strings"
	"time"
)

const (
	defaultBaseURL = "https://www.fincen.gov/system/files/schema/base/"

	// maxFileSize is the largest schema file that the command downloads.
	// The largest official file (BSA_XML_2.0.xsd) is less than 1 MB.
	maxFileSize = 32 << 20

	userAgent = "moov-io/fincen xsdcheck (+https://github.com/moov-io/fincen)"
)

func main() {
	os.Exit(run(context.Background(), os.Args[1:], os.Stdout, os.Stderr))
}

func run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	fset := flag.NewFlagSet("xsdcheck", flag.ContinueOnError)
	fset.SetOutput(stderr)
	dir := fset.String("dir", "data/xsd", "directory with SHA256SUMS and the bundled schema files")
	baseURL := fset.String("base-url", defaultBaseURL, "URL of the official schema directory")
	timeout := fset.Duration("timeout", 20*time.Second, "timeout for each download")
	if err := fset.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if fset.NArg() > 0 {
		fmt.Fprintf(stderr, "xsdcheck: unexpected arguments: %v\n", fset.Args())
		return 2
	}

	base, err := url.Parse(*baseURL)
	if err != nil || base.Scheme == "" || base.Host == "" {
		fmt.Fprintf(stderr, "xsdcheck: incorrect -base-url %q\n", *baseURL)
		return 2
	}
	if !strings.HasSuffix(base.Path, "/") {
		base.Path += "/"
	}

	sums, err := readSums(os.DirFS(*dir))
	if err != nil {
		fmt.Fprintf(stderr, "xsdcheck: %v\n", err)
		return 2
	}

	client := &http.Client{Timeout: *timeout}
	failed := false
	check(ctx, client, base, sums, func(r Result) {
		// Write each result when it is ready, so the output shows the progress.
		fmt.Fprintln(stdout, r)
		if r.Status != StatusSame {
			failed = true
		}
	})
	if failed {
		fmt.Fprintf(stdout, "\nThe official schema files are different from %s. See %s/README.md to update the bundle.\n", *dir, *dir)
		return 1
	}
	fmt.Fprintf(stdout, "\nAll %d files are the same as the official files.\n", len(sums))
	return 0
}

// Status is the result of the check for one file.
type Status string

const (
	StatusSame      Status = "SAME"
	StatusDifferent Status = "DIFFERENT"
	StatusError     Status = "ERROR"
	StatusNew       Status = "NEW"
)

// Result is the result of the check for one file.
type Result struct {
	Name   string
	Status Status
	Detail string
}

func (r Result) String() string {
	if r.Detail == "" {
		return fmt.Sprintf("%-9s %s", r.Status, r.Name)
	}
	return fmt.Sprintf("%-9s %s (%s)", r.Status, r.Name, r.Detail)
}

// readSums reads SHA256SUMS ("<sha256>  <path>" on each line) from fsys.
func readSums(fsys fs.FS) (map[string]string, error) {
	bs, err := fs.ReadFile(fsys, "SHA256SUMS")
	if err != nil {
		return nil, fmt.Errorf("reading SHA256SUMS: %w", err)
	}
	sums := make(map[string]string)
	scanner := bufio.NewScanner(bytes.NewReader(bs))
	for n := 1; scanner.Scan(); n++ {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) != 2 || len(fields[0]) != sha256.Size*2 {
			return nil, fmt.Errorf("SHA256SUMS line %d: incorrect format: %q", n, line)
		}
		name := strings.TrimPrefix(fields[1], "*")
		if !fs.ValidPath(name) {
			return nil, fmt.Errorf("SHA256SUMS line %d: incorrect path %q", n, name)
		}
		if _, ok := sums[name]; ok {
			return nil, fmt.Errorf("SHA256SUMS line %d: %s is in the list two times", n, name)
		}
		sums[name] = strings.ToLower(fields[0])
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("reading SHA256SUMS: %w", err)
	}
	if len(sums) == 0 {
		return nil, errors.New("SHA256SUMS has no files")
	}
	return sums, nil
}

// check downloads each file in sums from base. It calls report with one result for
// each file, and one result for each new file that a downloaded file refers to.
func check(ctx context.Context, client *http.Client, base *url.URL, sums map[string]string, report func(Result)) {
	names := make([]string, 0, len(sums))
	for name := range sums {
		names = append(names, name)
	}
	sort.Strings(names)

	newFiles := make(map[string]string) // new file -> file that refers to it
	for _, name := range names {
		bs, err := download(ctx, client, base, name)
		if err != nil {
			report(Result{Name: name, Status: StatusError, Detail: err.Error()})
			continue
		}
		got := sha256.Sum256(bs)
		if hex.EncodeToString(got[:]) == sums[name] {
			report(Result{Name: name, Status: StatusSame})
		} else {
			report(Result{Name: name, Status: StatusDifferent, Detail: "sha256 " + hex.EncodeToString(got[:])})
		}

		refs, err := references(name, bs)
		if err != nil {
			report(Result{Name: name, Status: StatusError, Detail: err.Error()})
			continue
		}
		for _, ref := range refs {
			if _, ok := sums[ref]; ok {
				continue
			}
			if _, ok := newFiles[ref]; !ok {
				newFiles[ref] = name
			}
		}
	}

	added := make([]string, 0, len(newFiles))
	for name := range newFiles {
		added = append(added, name)
	}
	sort.Strings(added)
	for _, name := range added {
		report(Result{Name: name, Status: StatusNew, Detail: "referenced by " + newFiles[name]})
	}
}

func download(ctx context.Context, client *http.Client, base *url.URL, name string) ([]byte, error) {
	u := base.ResolveReference(&url.URL{Path: name})
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", userAgent)
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GET %s: HTTP %d", u, resp.StatusCode)
	}
	bs, err := io.ReadAll(io.LimitReader(resp.Body, maxFileSize+1))
	if err != nil {
		return nil, fmt.Errorf("GET %s: %w", u, err)
	}
	if len(bs) > maxFileSize {
		return nil, fmt.Errorf("GET %s: file is larger than %d bytes", u, maxFileSize)
	}
	return bs, nil
}

// references returns the relative schema locations of the import, include, and
// redefine elements in the schema file name, as paths from the schema directory.
// Absolute locations (for example https://...) are not returned; catalog.xml maps them.
func references(name string, bs []byte) ([]string, error) {
	var out []string
	dec := xml.NewDecoder(bytes.NewReader(bs))
	for {
		tok, err := dec.Token()
		if errors.Is(err, io.EOF) {
			return out, nil
		}
		if err != nil {
			return nil, fmt.Errorf("%s is not well-formed XML: %w", name, err)
		}
		start, ok := tok.(xml.StartElement)
		if !ok || start.Name.Space != "http://www.w3.org/2001/XMLSchema" {
			continue
		}
		switch start.Name.Local {
		case "import", "include", "redefine":
		default:
			continue
		}
		for _, attr := range start.Attr {
			if attr.Name.Local != "schemaLocation" || attr.Name.Space != "" {
				continue
			}
			loc := strings.TrimSpace(attr.Value)
			if loc == "" || strings.Contains(loc, ":") || strings.HasPrefix(loc, "/") {
				continue
			}
			p := path.Join(path.Dir(name), loc)
			if fs.ValidPath(p) {
				out = append(out, p)
			}
		}
	}
}
