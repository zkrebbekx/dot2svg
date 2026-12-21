package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	. "github.com/smartystreets/goconvey/convey"

	"github.com/zkrebbekx/dot2svg"
)

const graph = "digraph { A -> B }"

// runArgs runs the CLI with src on stdin and returns stdout and stderr.
func runArgs(src string, args ...string) (stdout, stderr string, err error) {
	var out, errOut bytes.Buffer
	err = run(args, strings.NewReader(src), &out, &errOut)
	return out.String(), errOut.String(), err
}

func TestRun(t *testing.T) {
	Convey("Given DOT on stdin", t, func() {
		Convey("When run with the default format", func() {
			out, _, err := runArgs(graph)

			Convey("Then it writes SVG to stdout", func() {
				So(err, ShouldBeNil)
				So(out, ShouldContainSubstring, "<svg")
			})
		})

		Convey("When run with -format mmd", func() {
			out, _, err := runArgs(graph, "-format", "mmd")

			Convey("Then it writes Mermaid source", func() {
				So(err, ShouldBeNil)
				So(out, ShouldStartWith, "graph TB\n")
			})
		})

		Convey("When run with -format png", func() {
			out, _, err := runArgs(graph, "-format", "png")

			Convey("Then it writes a PNG", func() {
				So(err, ShouldBeNil)
				So(strings.HasPrefix(out, "\x89PNG"), ShouldBeTrue)
			})
		})

		Convey("When run with an unknown format", func() {
			_, _, err := runArgs(graph, "-format", "gif")

			Convey("Then it reports the format", func() {
				So(errors.Is(err, errBadFormat), ShouldBeTrue)
			})
		})

		Convey("When the DOT is malformed", func() {
			_, _, err := runArgs("not a graph")

			Convey("Then it returns the ParseError", func() {
				var pe *dot2svg.ParseError
				So(errors.As(err, &pe), ShouldBeTrue)
			})
		})

		Convey("When run with -version", func() {
			out, _, err := runArgs("", "-version")

			Convey("Then it prints the version", func() {
				So(err, ShouldBeNil)
				So(out, ShouldEqual, "dot2svg dev\n")
			})
		})

		Convey("When run with an unknown flag", func() {
			_, stderr, err := runArgs("", "-nope")

			Convey("Then it returns the flag error and prints usage", func() {
				So(err, ShouldNotBeNil)
				So(stderr, ShouldContainSubstring, "Usage:")
			})
		})
	})

	Convey("Given DOT files on disk", t, func() {
		dir := t.TempDir()
		a := filepath.Join(dir, "a.dot")
		b := filepath.Join(dir, "b.dot")
		So(writeFile(a, []byte(graph)), ShouldBeNil)
		So(writeFile(b, []byte(graph)), ShouldBeNil)

		Convey("When one file is rendered with -o", func() {
			out := filepath.Join(dir, "out.svg")
			_, _, err := runArgs("", "-o", out, a)

			Convey("Then the output file holds SVG", func() {
				So(err, ShouldBeNil)
				data, readErr := os.ReadFile(filepath.Clean(out))
				So(readErr, ShouldBeNil)
				So(string(data), ShouldContainSubstring, "<svg")
			})
		})

		Convey("When several files are rendered", func() {
			_, stderr, err := runArgs("", "-format", "mmd", a, b)

			Convey("Then each gets a sibling output file", func() {
				So(err, ShouldBeNil)
				_, statErr := os.Stat(filepath.Join(dir, "b.mmd"))
				So(statErr, ShouldBeNil)
				So(stderr, ShouldContainSubstring, "wrote")
			})
		})

		Convey("When several files are rendered with -o", func() {
			_, _, err := runArgs("", "-o", "x.svg", a, b)

			Convey("Then it refuses", func() {
				So(errors.Is(err, errOutWithBatch), ShouldBeTrue)
			})
		})

		Convey("When several files are rendered in an unknown format", func() {
			_, _, err := runArgs("", "-format", "gif", a, b)

			Convey("Then it reports the format", func() {
				So(errors.Is(err, errBadFormat), ShouldBeTrue)
			})
		})

		Convey("When an input file is missing", func() {
			_, _, err := runArgs("", filepath.Join(dir, "missing.dot"))

			Convey("Then the read error is returned", func() {
				So(err, ShouldNotBeNil)
			})
		})
	})
}
