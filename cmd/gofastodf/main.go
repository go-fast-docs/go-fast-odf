// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

// Command gofastodf extracts OpenDocument files (odt, ods, odp, odg and
// the flat fodt, fods, fodp, fodg) into the shared document model of the go-fast
// libraries and prints them as JSON, Markdown or plain text.
//
//	gofastodf [flags] file-or-directory...
//
// A directory stands for the files in it and below it whose extensions
// are in the extensions table below (not .otm or .oth). With one input
// the JSON is indented; with several, each document is one line. Only
// the documents go to standard output: everything said about them goes
// to standard error, and the exit status is 1 if any input could not be
// read.
//
// Its shape follows go-fast-ooxml's command gofastooxml (same author and
// licence).
package main

import (
	"archive/zip"
	"bufio"
	"bytes"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/signal"
	"path/filepath"
	"runtime/debug"
	"sort"
	"strconv"
	"strings"

	"github.com/go-fast-docs/go-fast-core"
	"github.com/go-fast-docs/go-fast-core/imagefile"
	"github.com/go-fast-docs/go-fast-odf"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	os.Exit(run(ctx, os.Args[1:], os.Stdout, os.Stderr))
}

// The extensions of the files this command picks out of a directory.
var extensions = map[string]bool{
	".odt": true, ".ott": true, ".odm": true, ".ods": true, ".ots": true, ".odp": true, ".otp": true,
	".odg": true, ".otg": true, ".fodt": true, ".fods": true, ".fodp": true, ".fodg": true,
}

// childTypes are the media types of the embedded documents this command
// hands to this library: the OpenDocument formats it reads. Anything else
// (an OLE object, a chart, formula or image held alone) is listed and
// not read: the command gofast of github.com/go-fast-docs/go-fast reads
// documents with files of other formats in them.
var childTypes = map[string]bool{
	"application/vnd.oasis.opendocument.text":                  true,
	"application/vnd.oasis.opendocument.text-template":         true,
	"application/vnd.oasis.opendocument.text-master":           true,
	"application/vnd.oasis.opendocument.text-master-template":  true,
	"application/vnd.oasis.opendocument.text-web":              true,
	"application/vnd.oasis.opendocument.spreadsheet":           true,
	"application/vnd.oasis.opendocument.spreadsheet-template":  true,
	"application/vnd.oasis.opendocument.presentation":          true,
	"application/vnd.oasis.opendocument.presentation-template": true,
	"application/vnd.oasis.opendocument.graphics":              true,
	"application/vnd.oasis.opendocument.graphics-template":     true,
	"application/vnd.oasis.opendocument.text-flat-xml":         true,
	"application/vnd.oasis.opendocument.spreadsheet-flat-xml":  true,
	"application/vnd.oasis.opendocument.presentation-flat-xml": true,
	"application/vnd.oasis.opendocument.graphics-flat-xml":     true,
}

// lookBytes bounds what is decompressed of an embedded file to tell whether it
// is read (reads), as each file that is shown is looked at, and then read on
// the limit of the document.
const lookBytes = 256 << 10

// reads reports whether the command reads an embedded document
// (Options.ChildReads): one of childTypes that is a flat file, or a package
// with a content.xml whose manifest names no encryption. Whether the password
// given opens an encrypted one is not tried: it counts as not read. So does
// one whose manifest is longer than lookBytes: the text of its picture is then
// given twice and not lost.
func reads(_, mime string, r io.ReaderAt, size int64) bool {
	if !childTypes[mime] || r == nil {
		return false
	}
	if strings.HasSuffix(mime, "-flat-xml") {
		return true
	}
	z, err := zip.NewReader(r, size)
	if err != nil {
		return false
	}
	content := false
	for _, f := range z.File {
		switch f.Name {
		case "content.xml":
			content = true
		case "META-INF/manifest.xml":
			m, err := f.Open()
			if err != nil {
				return false
			}
			manifest, err := io.ReadAll(io.LimitReader(m, lookBytes+1))
			m.Close()
			if err != nil || len(manifest) > lookBytes || bytes.Contains(manifest, []byte("encryption-data")) {
				return false
			}
		}
	}
	return content
}

// run is the command: it reads args and writes documents to stdout and
// messages to stderr, and returns the exit status.
func run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("gofastodf", flag.ContinueOnError)
	flags.SetOutput(stderr)
	var (
		format   = flags.String("format", "json", "what to print: json, markdown, html or text")
		output   = flags.String("o", "", "write to this file instead of standard output")
		parts    = flags.String("parts", "", "parts to read, by number: 3, or 2-5 (the body of a text document is part 1; sheets and slides count from 1)")
		cells    = flags.Bool("cells", false, "report what the cells of a spreadsheet hold besides what they show: formulas, types and stored values")
		rounded  = flags.Bool("rounded", false, "write numbers of a spreadsheet and of charts as the document shows them, rounded by their formats, and not with every digit they are stored with")
		password = flags.String("password", "", "password of an encrypted file, and of encrypted files embedded in it")
		maxCells = flags.Int64("max-cells", 0, "table cells kept from a document (0: the default, 20 million; -1: no limit)")
		maxBytes = flags.Int64("max-decoded-bytes", 0, "decompressed bytes read from a file and the files embedded in it (0: the default, 2 GiB; -1: no limit)")
		maxText  = flags.Int64("max-text-bytes", 0, "bytes of text a document and the files embedded in it may hold (0: the default, 256 MiB and 8 times the size of the file; -1: no limit)")
		timeout  = gofastcore.AddTimeoutFlag(flags, "")
		quiet    = flags.Bool("quiet", false, "say nothing about files that were read; failures are still reported")
		version  = flags.Bool("version", false, "print the version and exit")
	)
	// The flags shared by every go-fast command (go-fast-core's documentation, "Commands").
	gofastcore.AddSpansFlag(flags, "")
	pictures := imagefile.AddFlags(flags, "")
	renderFlags := gofastcore.AddRenderFlags(flags)
	unused := gofastcore.AddUnusedMastersFlag(flags)
	flags.Usage = func() {
		fmt.Fprintln(stderr, "usage: gofastodf [flags] file-or-directory...")
		fmt.Fprintln(stderr, "Extracts OpenDocument files. A directory stands for the OpenDocument files in it and below it.")
		flags.PrintDefaults()
	}
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if *version {
		fmt.Fprintln(stdout, "gofastodf", moduleVersion())
		return 0
	}
	fail := func(format string, args ...any) int {
		fmt.Fprintf(stderr, "gofastodf: "+format+"\n", args...)
		return 2
	}
	if flags.NArg() == 0 {
		flags.Usage()
		return 2
	}
	if *format != "json" && *format != "markdown" && *format != "html" && *format != "text" {
		return fail("unknown format %q: json, markdown, html or text", *format)
	}
	if *timeout < 0 {
		return fail("-timeout wants 0 (no limit) or more, not %v", *timeout)
	}
	opts := gofastcore.Options{Spans: renderFlags.Spans(*format), Cells: *cells, Rounded: *rounded, Password: *password}
	opts.UnusedMasters = *unused
	opts.Limits.MaxDecodedBytes, opts.Limits.MaxTextBytes = *maxBytes, *maxText
	mode, saver, err := pictures.Output(imagefile.Target{Format: *format, File: *output}, renderFlags)
	if err != nil {
		return fail("%v", err)
	}
	opts.Images = mode
	if *parts != "" {
		first, last, ok := strings.Cut(*parts, "-")
		if !ok {
			last = first
		}
		a, err1 := strconv.Atoi(strings.TrimSpace(first))
		b, err2 := strconv.Atoi(strings.TrimSpace(last))
		if err1 != nil || err2 != nil || a < 1 || b < a {
			return fail("-parts wants a number or a range such as 2-5, not %q", *parts)
		}
		opts.Parts = gofastcore.PartRange{First: a, Last: b}
	}
	extractor := &gofastodf.Extractor{MaxCells: *maxCells}
	// An embedded object or document is read too if it is one of the
	// formats of this library, decided by its media type. Core's depth
	// limit (Limits.MaxDepth) bounds how deeply they nest.
	opts.Child = func(ctx context.Context, name, mime string, r io.ReaderAt, size int64, o *gofastcore.Options) (*gofastcore.Document, error) {
		if !childTypes[mime] {
			return nil, fmt.Errorf("gofastodf: no extractor for %q: %w", mime, gofastcore.ErrUnsupported)
		}
		return extractor.Extract(ctx, r, size, o)
	}
	opts.Child = gofastcore.PointToGofast(opts.Child)
	render := &gofastcore.RenderOptions{}
	renderFlags.Apply(render)
	if *format == "json" || render.Children || renderFlags.Separate() {
		// Where -children=false leaves the embedded documents out, the text
		// drawn in the pictures that stand for them is given.
		opts.ChildReads = reads
	}

	var inputs []string
	status := 0
	for _, arg := range flags.Args() {
		info, err := os.Stat(arg)
		if err != nil {
			fmt.Fprintf(stderr, "gofastodf: %v\n", err)
			status = 1
			continue
		}
		if !info.IsDir() {
			inputs = append(inputs, arg)
			continue
		}
		var found []string
		err = filepath.WalkDir(arg, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				fmt.Fprintf(stderr, "gofastodf: %v\n", err)
				status = 1
				return nil
			}
			// LibreOffice keeps a lock file named ".~lock.*#" beside an
			// open file.
			if !d.IsDir() && extensions[strings.ToLower(filepath.Ext(path))] && !strings.HasPrefix(d.Name(), ".~lock.") {
				found = append(found, path)
			}
			return nil
		})
		if err != nil {
			fmt.Fprintf(stderr, "gofastodf: %v\n", err)
			status = 1
		}
		sort.Strings(found)
		inputs = append(inputs, found...)
	}

	out := stdout
	if *output != "" {
		file, err := os.Create(*output)
		if err != nil {
			fmt.Fprintf(stderr, "gofastodf: %v\n", err)
			return 1
		}
		defer file.Close()
		out = file
	}
	w := bufio.NewWriter(out)
	defer w.Flush()

	// JSON: indented for one input, one line per document for several.
	var jsonOpts *gofastcore.JSONOptions
	if len(inputs) == 1 {
		jsonOpts = &gofastcore.JSONOptions{Indent: "  "}
	}
	// HTML: a page for one document, one page of all for several.
	page := gofastcore.NewHTMLStream(w, render, len(inputs) == 1 && !renderFlags.Separate())

	written := 0
	for _, path := range inputs {
		if ctx.Err() != nil {
			fmt.Fprintln(stderr, "gofastodf: interrupted")
			return 1
		}
		o := opts
		o.Name = filepath.Base(path)
		fctx, timed := gofastcore.StartFile(ctx, *timeout, 0)
		doc, err := extractor.ExtractFile(fctx, path, &o)
		err = timed(err)
		if err == nil {
			err = saver.Save(doc, "")
		}
		if err != nil {
			fmt.Fprintf(stderr, "%s: %v\n", path, err)
			status = 1
			continue
		}
		if !*quiet {
			if note := doc.Remarks("-max-cells=Extractor.MaxCells", "-max-decoded-bytes", "-max-text-bytes"); note != "" {
				fmt.Fprintf(stderr, "%s: %s\n", path, note)
			}
		}
		// With -children=separate, each embedded document is a document of
		// its own after its parent, traced to where it stands.
		docs := []*gofastcore.Document{doc}
		if renderFlags.Separate() {
			docs = doc.Separate()
		}
		for i, d := range docs {
			if err != nil {
				break
			}
			switch *format {
			case "json":
				o := jsonOpts
				if len(docs) > 1 {
					o = nil // one line per document
				}
				if err = d.WriteJSON(w, o); err == nil {
					err = w.WriteByte('\n')
				}
			case "html":
				name := ""
				if i == 0 {
					name = path // an embedded document begins with the line that names it
				}
				err = page.Write(d, name)
			case "markdown":
				if i > 0 {
					fmt.Fprintln(w)
				}
				if len(inputs) > 1 && i == 0 {
					if written > 0 {
						fmt.Fprintln(w)
					}
					fmt.Fprintf(w, "<!-- %s -->\n\n", strings.ReplaceAll(path, "--", "- -"))
				}
				if err = d.WriteMarkdown(w, render); err == nil {
					_, err = fmt.Fprintln(w)
				}
			default:
				if i > 0 {
					fmt.Fprintln(w)
				}
				if len(inputs) > 1 && i == 0 {
					if written > 0 {
						fmt.Fprintln(w)
					}
					fmt.Fprintf(w, "==> %s <==\n", path)
				}
				if err = d.WriteText(w, render); err == nil {
					_, err = fmt.Fprintln(w)
				}
			}
		}
		if err == nil {
			err = w.Flush()
		}
		if err != nil {
			fmt.Fprintf(stderr, "gofastodf: writing %s: %v\n", path, err)
			return 1
		}
		written++
	}
	if *format == "html" {
		err := page.Close()
		if err == nil {
			err = w.Flush()
		}
		if err != nil {
			fmt.Fprintf(stderr, "gofastodf: %v\n", err)
			return 1
		}
	}
	return status
}

// moduleVersion is the version this command was built from.
func moduleVersion() string {
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" {
		return info.Main.Version
	}
	return "(devel)"
}
