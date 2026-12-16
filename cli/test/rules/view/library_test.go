// SPDX-License-Identifier: Apache-2.0

package view

import "github.com/openfjord/of-lang/cli/test/rules"

// libraryDefs are the definitions that the views of the specs present.
const libraryDefs = `
	Book:
	  is: Kind
	  definition: A book that the library lends.

	Shelf:
	  is: Kind
	  definition: A shelf that holds books.

	onShelf:
	  is: Link
	  from: Book
	  to: Shelf
	  reads: "{from} is on {to}"
	  definition: The shelf that holds the book.
`

// library returns the library package with the given files of views/.
func library(files ...rules.PackageFile) rules.Package {
	return rules.Pkg(append([]rules.PackageFile{rules.File(rules.DefsPath, libraryDefs)}, files...)...)
}
