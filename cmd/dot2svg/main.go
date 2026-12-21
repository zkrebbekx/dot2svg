// Command dot2svg renders a Graphviz DOT graph to SVG (or Mermaid source,
// or PNG) without depending on the native Graphviz binary.
//
// Usage:
//
//	dot2svg [flags] [input ...]
//
// With no input file (or "-"), source is read from stdin and output is
// written to stdout (or -o). With multiple input files, each FILE.dot is
// rendered to FILE.svg (or .mmd/.png) and -o is not allowed.
//
//	dot2svg graph.dot > graph.svg
//	terraform graph | dot2svg > graph.svg
//	go tool pprof -dot ./bin cpu.prof | dot2svg -o profile.svg
//	dot2svg -format mmd -o graph.mmd graph.dot
//	dot2svg a.dot b.dot   # writes a.svg, b.svg
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	mermaid "github.com/zkrebbekx/go-mermaid"
	"github.com/zkrebbekx/go-mermaid/raster"

	"github.com/zkrebbekx/dot2svg"
)

// version is set at build time via -ldflags "-X main.version=...".
var version = "dev"

var (
	errOutWithBatch = errors.New("-o cannot be used with multiple input files")
	errBadFormat    = errors.New("unknown -format (want svg, mmd, or png)")
)

func main() {
	if err := run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "dot2svg:", err)
		os.Exit(1)
	}
}

// options holds the parsed render flags.
type options struct {
	format string
	scale  float64
	opts   []mermaid.Option
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("dot2svg", flag.ContinueOnError)
	fs.SetOutput(stderr)
	format := fs.String("format", "svg", "output format: svg, mmd, png")
	out := fs.String("o", "", "output file (single-input mode only; default stdout)")
	theme := fs.String("theme", "default", "color theme: default, dark, neutral, forest, base")
	scale := fs.Float64("scale", 1, "PNG scale factor")
	showVersion := fs.Bool("version", false, "print version and exit")
	fs.Usage = func() { usage(fs) }
	if err := fs.Parse(args); err != nil {
		return err
	}

	if *showVersion {
		_, err := fmt.Fprintln(stdout, "dot2svg", version)
		return err
	}

	o := options{format: *format, scale: *scale, opts: []mermaid.Option{mermaid.WithTheme(mermaid.Theme(*theme))}}

	files := fs.Args()
	if len(files) > 1 {
		if *out != "" {
			return errOutWithBatch
		}
		return renderBatch(files, o, stderr)
	}

	src, err := readInput(firstArg(files), stdin)
	if err != nil {
		return err
	}
	data, err := o.render(src)
	if err != nil {
		return err
	}
	if *out == "" || *out == "-" {
		_, err = stdout.Write(data)
		return err
	}
	return writeFile(*out, data)
}

// render produces output in the requested format for one DOT document.
func (o options) render(src []byte) ([]byte, error) {
	switch o.format {
	case "mmd":
		mmd, err := dot2svg.ToMermaid(src)
		return []byte(mmd), err
	case "png":
		mmd, err := dot2svg.ToMermaid(src)
		if err != nil {
			return nil, err
		}
		return raster.PNG(mmd, o.scale, o.opts...)
	case "svg":
		return dot2svg.Render(src, o.opts...)
	default:
		return nil, fmt.Errorf("%w: %q", errBadFormat, o.format)
	}
}

// renderBatch renders each input file to a sibling output file, with the
// extension matching the format.
func renderBatch(files []string, o options, stderr io.Writer) error {
	ext, err := extFor(o.format)
	if err != nil {
		return err
	}
	for _, f := range files {
		src, err := os.ReadFile(filepath.Clean(f))
		if err != nil {
			return err
		}
		data, err := o.render(src)
		if err != nil {
			return fmt.Errorf("%s: %w", f, err)
		}
		dst := strings.TrimSuffix(f, filepath.Ext(f)) + ext
		if err := writeFile(dst, data); err != nil {
			return err
		}
		if _, err := fmt.Fprintln(stderr, "wrote", dst); err != nil {
			return err
		}
	}
	return nil
}

func extFor(format string) (string, error) {
	switch format {
	case "svg":
		return ".svg", nil
	case "mmd":
		return ".mmd", nil
	case "png":
		return ".png", nil
	default:
		return "", fmt.Errorf("%w: %q", errBadFormat, format)
	}
}

func readInput(path string, stdin io.Reader) ([]byte, error) {
	if path == "" || path == "-" {
		return io.ReadAll(stdin)
	}
	return os.ReadFile(filepath.Clean(path))
}

// writeFile writes data to path with os.Create, so the file mode follows the
// umask like any other file the user creates.
func writeFile(path string, data []byte) error {
	f, err := os.Create(filepath.Clean(path))
	if err != nil {
		return err
	}
	if _, err := f.Write(data); err != nil {
		_ = f.Close()
		return err
	}
	return f.Close()
}

func firstArg(args []string) string {
	if len(args) == 0 {
		return ""
	}
	return args[0]
}

func usage(fs *flag.FlagSet) {
	_, _ = fmt.Fprintf(fs.Output(), `dot2svg %s - render Graphviz DOT to SVG (pure Go, no graphviz binary)

Usage:
  dot2svg [flags] [input ...]

Flags:
`, version)
	fs.PrintDefaults()
}
