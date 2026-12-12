// SPDX-License-Identifier: Apache-2.0

package ui_test

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"maps"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/openfjord/of-lang/cli/internal/operator"
)

// startUI runs of-lang ui on a free port in dir, and returns the URL that
// it prints. The server stops when the spec ends.
func startUI(dir string) string {
	GinkgoHelper()
	ctx, cancel := context.WithCancel(context.Background())
	out, w := io.Pipe()
	done := make(chan int, 1)
	go func() {
		done <- operator.Run(ctx, []string{"-C", dir, "ui", "--port", "0", "--no-window"}, strings.NewReader(""), w, GinkgoWriter, "test")
		_ = w.Close()
	}()
	DeferCleanup(func() {
		cancel()
		Eventually(done).Should(Receive(Equal(0)))
	})
	line, err := bufio.NewReader(out).ReadString('\n')
	Expect(err).NotTo(HaveOccurred())
	go func() {
		_, _ = io.Copy(io.Discard, out)
	}()
	url, ok := strings.CutPrefix(strings.TrimSpace(line), "of-lang ui: ")
	Expect(ok).To(BeTrue(), line)
	url, _, _ = strings.Cut(url, " ")
	return url
}

// writeFiles writes a package into a new folder, and returns the folder.
// Each package that has no README.md gets a short one (PK19).
func writeFiles(files map[string]string) string {
	GinkgoHelper()
	dir := GinkgoT().TempDir()
	files = maps.Clone(files)
	for name := range maps.Keys(files) {
		if path.Base(name) != "package.yaml" {
			continue
		}
		if readme := path.Join(path.Dir(name), "README.md"); files[readme] == "" {
			files[readme] = "# A package of a spec\n"
		}
	}
	for name, text := range files {
		p := filepath.Join(dir, filepath.FromSlash(name))
		Expect(os.MkdirAll(filepath.Dir(p), 0o755)).To(Succeed())
		Expect(os.WriteFile(p, []byte(text), 0o644)).To(Succeed())
	}
	return dir
}

// sendJSON sends a request with a JSON body, and reads the answer.
func sendJSON(method, url string, body, into any) int {
	GinkgoHelper()
	data, err := json.Marshal(body)
	Expect(err).NotTo(HaveOccurred())
	req, err := http.NewRequest(method, url, bytes.NewReader(data))
	Expect(err).NotTo(HaveOccurred())
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	Expect(err).NotTo(HaveOccurred())
	defer resp.Body.Close()
	Expect(json.NewDecoder(resp.Body).Decode(into)).To(Succeed())
	return resp.StatusCode
}

// readVersion returns the version of the files that the server reads now.
func readVersion(base string) string {
	GinkgoHelper()
	var p struct {
		Version string `json:"version"`
	}
	Expect(getJSON(base+"/api/package", &p)).To(Equal(http.StatusOK))
	return p.Version
}

// editResult is the answer to an edit, or the error of one.
type editResult struct {
	Version  string `json:"version"`
	Message  string `json:"message"`
	Problems []struct {
		Severity string `json:"severity"`
		Message  string `json:"message"`
		Line     int    `json:"line"`
	} `json:"problems"`
}

// mapAnswer is the part of a map that the specs look at.
type mapAnswer struct {
	Title string `json:"title"`
	Bands []struct {
		ID string `json:"id"`
	} `json:"bands"`
	Boxes []struct {
		Name   string           `json:"name"`
		Sort   string           `json:"sort"`
		Band   string           `json:"band"`
		Anchor map[string]any   `json:"anchor"`
		Style  map[string]any   `json:"style"`
		Rows   []map[string]any `json:"rows"`
	} `json:"boxes"`
	Arrows []struct {
		Name string `json:"name"`
		From string `json:"from"`
		To   string `json:"to"`
	} `json:"arrows"`
	Problems []struct {
		Severity string `json:"severity"`
		Message  string `json:"message"`
		Line     int    `json:"line"`
	} `json:"problems"`
}

// listBoxNames returns the names of a map's boxes.
func listBoxNames(m mapAnswer) []string {
	out := []string{}
	for _, b := range m.Boxes {
		out = append(out, b.Name)
	}
	return out
}

// getJSON reads one answer of the API.
func getJSON(url string, into any) int {
	GinkgoHelper()
	resp, err := http.Get(url)
	Expect(err).NotTo(HaveOccurred())
	defer resp.Body.Close()
	Expect(json.NewDecoder(resp.Body).Decode(into)).To(Succeed())
	return resp.StatusCode
}

var _ = Describe("of-lang ui", func() {
	var base, dir string

	BeforeEach(func() {
		dir = writeFiles(map[string]string{
			"package.yaml": `package: "@acme/library"
version: 0.1.0
authors:
  - Ana Lima <ana@acme.example>
rdfNamespace: library
tags:
  - name: lending
    description: What lending needs.
`,
			"defs/library.of.yaml": `# A book, not a copy of it.
Book:
  is: Kind
  tags: [lending]
  definition: A title the library holds.
  fields:
    isbn:
      type: ISBN

Member:
  is: Kind
  tags: [lending]
  definition: A person who may borrow books.

borrowsBook:
  is: Link
  tags: [lending]
  from: Member
  to: Book
  reads: "{from} borrows {to}"
  definition: The member has the book now.

ISBN:
  is: ValueType
  tags: [lending]
  type: string
  definition: The number of a book.
`,
			"styles/lending.yaml": `title: Lending
hide:
  - { valueType: ISBN }
style:
  - select: { kind: Book }
    color: crimson
anchors:
  Member: { rightOf: Book }
`,
		})
		base = startUI(dir)
	})

	It("describes the package", func() {
		var p struct {
			Name           string   `json:"name"`
			PackageVersion string   `json:"packageVersion"`
			Version        string   `json:"version"`
			Files          []string `json:"files"`
			Tags           []struct {
				Name string `json:"name"`
			} `json:"tags"`
			Dependencies []any `json:"dependencies"`
			Stylesheets  []struct {
				Name  string `json:"name"`
				Title string `json:"title"`
			} `json:"stylesheets"`
		}
		Expect(getJSON(base+"/api/package", &p)).To(Equal(http.StatusOK))
		Expect(p.Name).To(Equal("@acme/library"))
		Expect(p.PackageVersion).To(Equal("0.1.0"))
		Expect(p.Version).NotTo(BeEmpty())
		Expect(p.Files).To(BeComparableTo([]string{"defs/library.of.yaml"}))
		Expect(p.Tags).To(HaveLen(1))
		Expect(p.Tags[0].Name).To(Equal("lending"))
		Expect(p.Dependencies).NotTo(BeNil())
		Expect(p.Dependencies).To(BeEmpty())
		Expect(p.Stylesheets).To(HaveLen(1))
		Expect(p.Stylesheets[0].Name).To(Equal("lending"))
		Expect(p.Stylesheets[0].Title).To(Equal("Lending"))
	})

	It("draws the default map", func() {
		var m mapAnswer
		Expect(getJSON(base+"/api/maps/default", &m)).To(Equal(http.StatusOK))
		Expect(listBoxNames(m)).To(Equal([]string{"Book", "Member", "ISBN"}))
		Expect(m.Arrows).To(HaveLen(1))
		Expect(m.Arrows[0].Name).To(Equal("borrowsBook"))
		Expect(m.Boxes[0].Rows).To(HaveLen(1))
		Expect(m.Boxes[0].Rows[0]["type"]).To(Equal("ISBN"))
		Expect(m.Problems).To(BeEmpty())
	})

	It("applies a stylesheet", func() {
		var m mapAnswer
		Expect(getJSON(base+"/api/maps/lending", &m)).To(Equal(http.StatusOK))
		Expect(m.Title).To(Equal("Lending"))
		Expect(listBoxNames(m)).To(Equal([]string{"Book", "Member"}))
		Expect(m.Boxes[0].Style["color"]).To(Equal("crimson"))
		Expect(m.Boxes[1].Anchor).To(Equal(map[string]any{"rightOf": "Book"}))
	})

	It("reports the problems of a stylesheet", func() {
		var r editResult
		Expect(sendJSON(http.MethodPut, base+"/api/stylesheets/broken", map[string]any{
			"baseVersion": readVersion(base),
			"text":        "show:\n  - { kind: Nope }\nstyle:\n  - select: { kind: Book }\n    color: light-dark(#fff, #000)\n",
		}, &r)).To(Equal(http.StatusOK))
		var m mapAnswer
		Expect(getJSON(base+"/api/maps/broken", &m)).To(Equal(http.StatusOK))
		Expect(m.Problems).To(HaveLen(3))
		Expect(m.Problems[0].Message).To(ContainSubstring("put a color with # in quotes"))
		Expect(m.Problems[1].Message).To(Equal("Nope is not a definition that the package can use"))
		Expect(m.Problems[2].Message).To(Equal("the selector chooses nothing"))
	})

	It("answers 404 for a stylesheet that is not there", func() {
		var e editResult
		Expect(getJSON(base+"/api/maps/nope", &e)).To(Equal(http.StatusNotFound))
	})

	It("reads a definition with what names it", func() {
		var d struct {
			Text     string `json:"text"`
			File     string `json:"file"`
			Line     int    `json:"line"`
			ReadOnly bool   `json:"readOnly"`
			NamedBy  struct {
				Links []struct {
					Name string `json:"name"`
				} `json:"links"`
			} `json:"namedBy"`
		}
		Expect(getJSON(base+"/api/definitions/Book", &d)).To(Equal(http.StatusOK))
		Expect(d.File).To(Equal("defs/library.of.yaml"))
		Expect(d.Line).To(Equal(1))
		Expect(d.Text).To(HavePrefix("# A book, not a copy of it.\nBook:\n"))
		Expect(d.ReadOnly).To(BeFalse())
		Expect(d.NamedBy.Links).To(HaveLen(1))
		Expect(d.NamedBy.Links[0].Name).To(Equal("borrowsBook"))
	})

	It("renames a definition in every file, and keeps the comments", func() {
		var r editResult
		Expect(sendJSON(http.MethodPost, base+"/api/edits", map[string]any{
			"baseVersion": readVersion(base),
			"operations":  []any{map[string]any{"op": "rename", "name": "Book", "newName": "Title"}},
		}, &r)).To(Equal(http.StatusOK))
		Expect(r.Problems).To(BeEmpty())
		data, err := os.ReadFile(filepath.Join(dir, "defs", "library.of.yaml"))
		Expect(err).NotTo(HaveOccurred())
		Expect(string(data)).To(ContainSubstring("# A book, not a copy of it.\nTitle:\n"))
		Expect(string(data)).To(ContainSubstring("to: Title"))
		style, err := os.ReadFile(filepath.Join(dir, "styles", "lending.yaml"))
		Expect(err).NotTo(HaveOccurred())
		Expect(string(style)).To(ContainSubstring("{ kind: Title }"))
	})

	It("adds a kind in a new file, with its import", func() {
		var r editResult
		Expect(sendJSON(http.MethodPost, base+"/api/edits", map[string]any{
			"baseVersion": readVersion(base),
			"operations": []any{map[string]any{
				"op": "addKind", "name": "Novel", "file": "defs/fiction.of.yaml",
				"definition": "A book that tells a story.", "extends": "Book",
			}},
		}, &r)).To(Equal(http.StatusOK))
		Expect(r.Problems).To(BeEmpty())
		data, err := os.ReadFile(filepath.Join(dir, "defs", "fiction.of.yaml"))
		Expect(err).NotTo(HaveOccurred())
		Expect(string(data)).To(Equal("import:\n  - from: file:library.of.yaml\n    use: [Book]\n\nNovel:\n  is: Kind\n  extends: Book\n  definition: A book that tells a story.\n"))
	})

	It("refuses an edit made against an older version", func() {
		var r editResult
		Expect(sendJSON(http.MethodPost, base+"/api/edits", map[string]any{
			"baseVersion": "old",
			"operations":  []any{map[string]any{"op": "rename", "name": "Book", "newName": "Title"}},
		}, &r)).To(Equal(http.StatusConflict))
		Expect(r.Version).To(Equal(readVersion(base)))
	})

	It("replaces the text of a definition, and checks the package", func() {
		var r editResult
		Expect(sendJSON(http.MethodPut, base+"/api/definitions/ISBN", map[string]any{
			"baseVersion": readVersion(base),
			"text":        "ISBN:\n  is: ValueType\n  tags: [lending]\n  type: string\n  definition: The number of a book.\n  pattern: \"^[0-9-]+$\"\n",
		}, &r)).To(Equal(http.StatusOK))
		Expect(r.Problems).To(BeEmpty())
		data, err := os.ReadFile(filepath.Join(dir, "defs", "library.of.yaml"))
		Expect(err).NotTo(HaveOccurred())
		Expect(string(data)).To(ContainSubstring("  pattern: \"^[0-9-]+$\"\n"))
	})
})

var _ = Describe("of-lang ui on a package that defines nothing", func() {
	var base string

	BeforeEach(func() {
		dir := writeFiles(map[string]string{
			"all/packages/library/package.yaml": `package: "@acme/library"
version: 0.1.0
authors:
  - Ana Lima <ana@acme.example>
rdfNamespace: library
exports:
  kinds: [Book]
`,
			"all/packages/library/README.md": "# Library\n\nThe books of the library.\n",
			"all/packages/library/defs/library.of.yaml": `Book:
  is: Kind
  definition: A title the library holds.
`,
			"all/packages/lending/package.yaml": `package: "@acme/lending"
version: 0.1.0
authors:
  - Ana Lima <ana@acme.example>
rdfNamespace: library
dependsOn:
  "@acme/library": ^0.1
`,
			"all/packages/lending/defs/lending.of.yaml": `import:
  - from: pkg:@acme/library
    use: [Book]

Member:
  is: Kind
  definition: A person who may borrow books.

borrowsBook:
  is: Link
  from: Member
  to: Book
  reads: "{from} borrows {to}"
  definition: The member has the book now.
`,
			"all/package.yaml": `package: "@acme/all"
version: 0.1.0
authors:
  - Ana Lima <ana@acme.example>
rdfNamespace: library
dependsOn:
  "@acme/library": ^0.1
  "@acme/lending": ^0.1
`,
			"all/styles/places.yaml": `title: Places
anchors:
  "@acme/lending": { x: 40, y: 600 }
  "@acme/library:defs/library.of.yaml": { x: 10, y: 20 }
  "@acme/library": { rightOf: Book }
`,
		})
		base = startUI(filepath.Join(dir, "all"))
	})

	It("draws every package it reads, the one with fewer dependencies first", func() {
		var m struct {
			mapAnswer
			Packages []struct {
				Name   string `json:"name"`
				Own    bool   `json:"own"`
				Readme string `json:"readme"`
			} `json:"packages"`
		}
		Expect(getJSON(base+"/api/maps/default", &m)).To(Equal(http.StatusOK))
		Expect(listBoxNames(m.mapAnswer)).To(Equal([]string{"Book", "Member"}))
		Expect(m.Arrows).To(HaveLen(1))
		Expect(m.Packages).To(HaveLen(2))
		Expect(m.Packages[0].Name).To(Equal("@acme/library"))
		Expect(m.Packages[1].Name).To(Equal("@acme/lending"))
		Expect(m.Packages[0].Own && m.Packages[1].Own).To(BeTrue())
		Expect(m.Packages[0].Readme).To(Equal("# Library\n\nThe books of the library.\n"))
		Expect(m.Packages[1].Readme).To(Equal("# A package of a spec\n"))
		Expect(m.Problems).To(BeEmpty())
	})

	It("pins a package and a band, by position only", func() {
		var m struct {
			mapAnswer
			Packages []struct {
				Name   string         `json:"name"`
				Anchor map[string]any `json:"anchor"`
			} `json:"packages"`
			Bands []struct {
				ID     string         `json:"id"`
				Anchor map[string]any `json:"anchor"`
			} `json:"bands"`
		}
		Expect(getJSON(base+"/api/maps/places", &m)).To(Equal(http.StatusOK))
		Expect(m.Packages[1].Name).To(Equal("@acme/lending"))
		Expect(m.Packages[1].Anchor).To(Equal(map[string]any{"x": 40.0, "y": 600.0}))
		Expect(m.Packages[0].Anchor).To(BeNil())
		Expect(m.Bands[0].ID).To(Equal("@acme/library:defs/library.of.yaml"))
		Expect(m.Bands[0].Anchor).To(Equal(map[string]any{"x": 10.0, "y": 20.0}))
		Expect(m.Problems).To(HaveLen(1))
		Expect(m.Problems[0].Message).To(ContainSubstring("@acme/library is a package, which the stylesheet places by x and y only"))
	})
})
