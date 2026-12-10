// SPDX-License-Identifier: Apache-2.0

package ui_test

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os"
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
		done <- operator.Run(ctx, []string{"-C", dir, "ui", "--port", "0"}, strings.NewReader(""), w, GinkgoWriter, "test")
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
func writeFiles(files map[string]string) string {
	GinkgoHelper()
	dir := GinkgoT().TempDir()
	for name, text := range files {
		p := filepath.Join(dir, filepath.FromSlash(name))
		Expect(os.MkdirAll(filepath.Dir(p), 0o755)).To(Succeed())
		Expect(os.WriteFile(p, []byte(text), 0o644)).To(Succeed())
	}
	return dir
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
	var base string

	BeforeEach(func() {
		dir := writeFiles(map[string]string{
			"package.yaml": `package: "@acme/library"
version: 0.1.0
authors:
  - Ana Lima <ana@acme.example>
rdfNamespace: library
tags:
  - name: lending
    description: What lending needs.
`,
			"defs/library.of.yaml": `Book:
  is: Kind
  tags: [lending]
  definition: A title the library holds.
`,
			"styles/lending.yaml": `title: Lending
show:
  - { tag: lending }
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

	It("answers 501 for an endpoint that is not built yet", func() {
		var e struct {
			Message string `json:"message"`
		}
		Expect(getJSON(base+"/api/maps/default", &e)).To(Equal(http.StatusNotImplemented))
		Expect(e.Message).To(Equal("not built yet"))
	})
})
