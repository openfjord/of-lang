// SPDX-License-Identifier: Apache-2.0

package test

// A second file of definitions, which imports Book from the library and is
// imported by it: the two files import each other.
const shelfDefs = `import:
  - from: file:library.of.yaml
    use: [Book]

Shelf:
  is: Kind
  definition: A shelf in the reading room.

holdsBook:
  is: Link
  from: Shelf
  to: Book
  reads: "{from} holds {to}"
  definition: The book stands on the shelf.
`

// Cases for the rules of files and statements (language/reference/files.md).
var filesRuleCases = []ruleCase{
	breaks("FL15", "file with another ending", "check",
		"files in defs/, examples/ and tests/ end in .of.yaml, .of.yml or .of.json (FL15)",
		newFile("examples/notes.txt", "notes\n")),
	breaks("FL15", "file that ends in yaml without of", "check",
		"files in defs/, examples/ and tests/ end in .of.yaml, .of.yml or .of.json (FL15)",
		newFile("examples/more.yaml", "member/ben:\n  is: Fact\n  kind: Member\n")),
	keeps("FL15", "file that ends in of.yml", "check",
		newFile("examples/more.of.yml", "import:\n  - from: file:../defs/library.of.yaml\n    use: [Member]\n\nmember/ben:\n  is: Fact\n  kind: Member\n")),

	breaks("FL18", "json file next to yaml files", "check",
		"; all the files of a package use one form (FL18)",
		newFile("examples/more.of.json", `{"import": [{"from": "file:../defs/library.of.yaml", "use": ["Member"]}], "member/ben": {"is": "Fact", "kind": "Member"}}`)),
	keeps("FL18", "yml file next to yaml files", "check",
		newFile("examples/more.of.yml", "import:\n  - from: file:../defs/library.of.yaml\n    use: [Member]\n\nmember/ben:\n  is: Fact\n  kind: Member\n")),

	breaks("FL1", "top-level key without is", "check",
		"notes does not say what it is: add an is: line (FL1)",
		addDef("notes:\n  definition: Some notes.\n")),
	breaks("FL1", "statement of an unknown sort", "check",
		"Shelf says is: Thing; a statement in defs/ is one of [Kind Link ValueType Rule Action Doc] (FL1)",
		addDef("Shelf:\n  is: Thing\n  definition: A shelf.\n")),
	keeps("FL1", "file with an import block and statements", "check",
		newFile("defs/shelf.of.yaml", shelfDefs),
		replace(libDefs, "Member:\n", "import:\n  - from: file:shelf.of.yaml\n    use: [Shelf]\n\nonShelf:\n  is: Link\n  from: Book\n  to: Shelf\n  reads: \"{from} stands on {to}\"\n  definition: The shelf where the book stands.\n\nMember:\n")),

	breaks("FL21", "rule without a type", "check",
		"rule memberHasBorrowedBook needs type: constraint or derivative (FL21)",
		replace(libDefs, "  is: Rule\n  type: derivative\n", "  is: Rule\n")),
	breaks("FL21", "rule of an unknown type", "check",
		`the type of rule memberHasBorrowedBook is constraint or derivative, not "inference" (FL21)`,
		replace(libDefs, "type: derivative", "type: inference")),
	keeps("FL21", "rule of each type", "check",
		addDef(aConstraint)),

	breaks("FL2", "misspelled key of a kind", "check",
		"definiton is not allowed here; allowed: [is definition extends oneOf examples notExamples fields links id tags docs] (FL2)",
		replace(libDefs, "  definition: A person with a library card.\n", "  definition: A person with a library card.\n  definiton: A reader.\n")),
	breaks("FL2", "unknown key of a fact", "check",
		"owner is not allowed here; a fact has is, kind, fields and links (FL2)",
		replace(libFacts, "member/ana:\n  is: Fact\n", "member/ana:\n  is: Fact\n  owner: ana\n")),
	keeps("FL2", "statement with pending", "check",
		addDef("Shelf:\n  is: Kind\n  pending: { added: true }\n  definition: A shelf in the reading room.\n")),

	breaks("FL3", "key twice in one mapping", "check",
		"definition appears twice (FL3)",
		replace(libDefs, "  definition: A person with a library card.\n", "  definition: A person with a library card.\n  definition: A reader.\n")),
	breaks("FL3", "statement twice in one file", "check",
		"Member appears twice (FL3)",
		addDef("Member:\n  is: Kind\n  definition: A reader.\n")),
	keeps("FL3", "same key in two mappings", "check",
		addDef("Shelf:\n  is: Kind\n  definition: A shelf in the reading room.\n")),

	breaks("FL4", "fact in defs", "check",
		"member/ben is a Fact; those belong in examples/ (FL4)",
		addDef("member/ben:\n  is: Fact\n  kind: Member\n")),
	breaks("FL4", "kind in a file of facts", "check",
		"Shelf says is: Kind; a file of facts holds only facts (FL4)",
		replace(libFacts, "member/ana:", "Shelf:\n  is: Kind\n  definition: A shelf.\n\nmember/ana:")),
	breaks("FL4", "fact in a test file", "test",
		"member/ben is a Fact; in tests/, a fact goes under facts: of the test that uses it, and a file of facts goes in examples/ (FL4)",
		replace(libTests, "anaBorrowsNothing:", "member/ben:\n  is: Fact\n  kind: Member\n\nanaBorrowsNothing:")),
	keeps("FL4", "each sort in its folder", "test"),

	breaks("FL5", "inverse name import", "check",
		"import cannot name a statement (FL5)",
		replace(libDefs, "  reads: \"{from} is borrowed by {to}\"\n", "  reads: \"{from} is borrowed by {to}\"\n  inverse: import\n")),
	keeps("FL5", "file with an import block", "check",
		newFile("defs/shelf.of.yaml", shelfDefs)),

	breaks("FL6", "names that differ only by case", "check",
		"hasborrowed differs from hasBorrowed, defined at",
		replace(libDefs, "memberHasBorrowedBook:\n", "hasborrowed:\n")),
	breaks("FL6", "inverse name that is a link", "check",
		"hasBorrowed is already defined at",
		replace(libDefs, "  reads: \"{from} is borrowed by {to}\"\n", "  reads: \"{from} is borrowed by {to}\"\n  inverse: hasBorrowed\n")),
	breaks("FL6", "names in two files", "check",
		"Book is already defined at",
		newFile("defs/more.of.yaml", "Book:\n  is: Kind\n  definition: A book.\n")),
	keeps("FL6", "inverse name of its own", "check",
		replace(libDefs, "  reads: \"{from} is borrowed by {to}\"\n", "  reads: \"{from} is borrowed by {to}\"\n  inverse: hasLoan\n")),

	breaks("FL7", "kind in lowerCamelCase", "check",
		"kind bookShelf must be UpperCamelCase (FL7)",
		addDef("bookShelf:\n  is: Kind\n  definition: A shelf.\n")),
	breaks("FL7", "value type in lowerCamelCase", "check",
		"value type title must be UpperCamelCase (FL7)",
		addDef("title:\n  is: ValueType\n  definition: The title of a book.\n  type: string\n")),
	breaks("FL7", "rule in UpperCamelCase", "check",
		"MemberHasBorrowedBook must be lowerCamelCase (FL7)",
		replace(libDefs, "memberHasBorrowedBook:\n", "MemberHasBorrowedBook:\n")),
	breaks("FL7", "test in UpperCamelCase", "test",
		"AnaBorrowsDune is not lowerCamelCase (FL7)",
		replace(libTests, "anaBorrowsDune:", "AnaBorrowsDune:")),
	keeps("FL7", "names of each sort", "test",
		addDef("Title:\n  is: ValueType\n  definition: The title of a book.\n  type: string\n")),

	breaks("FL8", "fact named as a definition", "check",
		"member is the name of the definition Member in package @acme/library, also when case is ignored; statements in a test file or a file of facts need their own names (FL8)",
		replace(libFacts, "member/ana:\n  is: Fact\n  kind: Member\n", "member/ana:\n  is: Fact\n  kind: Member\n\nmember:\n  is: Fact\n  kind: Member\n")),
	breaks("FL8", "fact of a test named as a definition", "test",
		"Book is the name of the definition Book in package @acme/library, also when case is ignored; facts need their own names (FL8)",
		replace(libTests, "    - name: member/ana\n      kind: Member\n    - name: book/dune", "    - name: member/ana\n      kind: Member\n    - name: Book\n      kind: Book\n      fields: { title: Book }\n    - name: book/dune")),
	breaks("FL8", "test named as a definition", "test",
		"hasBorrowed is the name of the definition hasBorrowed in package @acme/library, also when case is ignored; statements in a test file or a file of facts need their own names (FL8)",
		replace(libTests, "anaBorrowsDune:", "hasBorrowed:")),
	keeps("FL8", "facts with ids", "test"),

	breaks("FL9", "kind that is not imported", "check",
		"busy-week.of.yaml:11:1: Reader is not defined in this file or imported (FL9)",
		replace(libFacts, "kind: Member", "kind: Reader")),
	breaks("FL9", "kind of another file of definitions", "check",
		"Book is not defined in this file or imported (FL9)",
		newFile("defs/shelf.of.yaml", "Shelf:\n  is: Kind\n  definition: A shelf.\n\nholdsBook:\n  is: Link\n  from: Shelf\n  to: Book\n  reads: \"{from} holds {to}\"\n  definition: The book stands on the shelf.\n")),
	breaks("FL9", "kind in a test that the file does not import", "test",
		"Loan is not defined in this file or imported (FL9)",
		replace(libTests, "use: [Book, Member, Loan,", "use: [Book, Member,")),
	keeps("FL9", "names that a file imports", "check"),

	breaks("FL20", "import that a file of facts does not use", "check",
		"busy-week.of.yaml:3:53: hasBorrowed is imported and not used (FL20)",
		replace(libFacts, "borrowedBy]\n", "borrowedBy, hasBorrowed]\n")),
	breaks("FL20", "import that a test file does not use", "test",
		"memberHasBorrowedBook is imported and not used (FL20)",
		replace(libTests, "hasBorrowed]", "hasBorrowed, memberHasBorrowedBook]")),
	keeps("FL20", "name that only one version of a pending change uses", "check",
		replace(libFacts, "loan/1:\n  is: Fact\n  kind: Loan\n  links:\n    lentBook: book/dune\n    borrowedBy: member/ana\n",
			"loan/1:\n  is: Fact\n  kind: Loan\n  links:\n    lentBook: book/dune\n    borrowedBy: member/ana\n  pending:\n    updated:\n      kind: Loan\n      links:\n        lentBook: book/dune\n")),

	breaks("FL10", "file that does not exist", "check",
		"file:../defs/books.of.yaml does not exist (FL10)",
		replace(libFacts, "file:../defs/library.of.yaml", "file:../defs/books.of.yaml")),
	breaks("FL10", "name that the file does not define", "check",
		"Shelf is not defined in file:../defs/library.of.yaml (FL10)",
		replace(libFacts, "use: [Book,", "use: [Shelf, Book,"),
		replace(libFacts, "member/ana:", "shelf/1:\n  is: Fact\n  kind: Shelf\n\nmember/ana:")),
	breaks("FL10", "file outside the package", "check",
		"file:../../org/defs/org.of.yaml is outside package @acme/library; import from another package with pkg: (FL10)",
		newFile("../org/defs/org.of.yaml", "Team:\n  is: Kind\n  definition: A team.\n"),
		replace(libFacts, "    use: [Book, Member, Loan, lentBook, borrowedBy]\n", "    use: [Book, Member, Loan, lentBook, borrowedBy]\n  - from: file:../../org/defs/org.of.yaml\n    use: [Team]\n")),
	keeps("FL10", "file in a folder above", "check"),

	breaks("FL11", "package that is not in dependsOn", "check",
		"package @acme/org is not in dependsOn (FL11)",
		append(orgPackage(""), importTeam)...),
	breaks("FL11", "name that the package does not export", "check",
		"Team is not exported by package @acme/org (FL11)",
		withOrg("", importTeam)...),
	keeps("FL11", "name that the package exports", "check",
		withOrg("exports:\n  kinds: [Team]\n", importTeam)...),

	breaks("FL17", "import with an unknown scheme", "check",
		"https://acme.example/library.of.yaml must start with a scheme: file: or pkg: (FL17)",
		replace(libFacts, "file:../defs/library.of.yaml", "https://acme.example/library.of.yaml")),
	keeps("FL17", "imports with file:", "check"),

	breaks("FL12", "import renamed to a name that the file imports", "check",
		"Book is already a name in this file; rename one with as: (FL12)",
		replace(libFacts, "use: [Book, Member,", "use: [Book, { name: Member, as: Book },")),
	breaks("FL12", "import of a name that the file defines", "check",
		"Shelf is already a name in this file; rename one with as: (FL12)",
		newFile("defs/shelf.of.yaml", "import:\n  - from: file:library.of.yaml\n    use: [{ name: Book, as: Shelf }]\n\nShelf:\n  is: Kind\n  definition: A shelf.\n")),
	keeps("FL12", "import renamed with as", "check",
		replace(libFacts, "use: [Book,", "use: [{ name: Book, as: Title },"),
		replace(libFacts, "kind: Book", "kind: Title")),

	keeps("FL13", "inverse name imported alone", "check",
		replace(libDefs, "  reads: \"{from} is borrowed by {to}\"\n", "  reads: \"{from} is borrowed by {to}\"\n  inverse: hasLoan\n"),
		replace(libFacts, "use: [Book, Member, Loan, lentBook, borrowedBy]", "use: [Book, Member, Loan, lentBook, hasLoan]"),
		replace(libFacts, "member/ana:\n  is: Fact\n  kind: Member\n", "member/ana:\n  is: Fact\n  kind: Member\n  links:\n    hasLoan: loan/1\n"),
		replace(libFacts, "    borrowedBy: member/ana\n", "")),

	breaksAs("FL14", "FL10", "import of a field", "check",
		"title is not defined in file:../defs/library.of.yaml (FL10)",
		replace(libFacts, "use: [Book,", "use: [title, Book,")),
	keeps("FL14", "fields that a file uses without an import", "check"),

	keeps("FL19", "two files that import each other", "check",
		newFile("defs/shelf.of.yaml", shelfDefs),
		replace(libDefs, "Member:\n", "import:\n  - from: file:shelf.of.yaml\n    use: [Shelf]\n\nonShelf:\n  is: Link\n  from: Book\n  to: Shelf\n  reads: \"{from} stands on {to}\"\n  definition: The shelf where the book stands.\n\nMember:\n")),
}

// importTeam makes the file of facts import Team from @acme/org, and use it.
var importTeam = importTeamFrom("pkg:@acme/org")

// importTeamFrom makes the file of facts import Team from a source, and use
// it.
func importTeamFrom(from string) [3]string {
	return replace(libFacts, "    use: [Book, Member, Loan, lentBook, borrowedBy]\n\n", "    use: [Book, Member, Loan, lentBook, borrowedBy]\n  - from: "+from+"\n    use: [Team]\n\nteam/desk:\n  is: Fact\n  kind: Team\n\n")
}

// orgPackage is a package @acme/org, version 1.2.0, next to the library,
// with the extra keys of its manifest.
func orgPackage(manifest string) [][3]string {
	return [][3]string{
		newFile("../org/package.yaml", "package: \"@acme/org\"\nversion: 1.2.0\nauthors:\n  - Org team\nrdfNamespace: org\n"+manifest),
		newFile("../org/defs/org.of.yaml", "Team:\n  is: Kind\n  definition: A group of people who work together.\n\nmemberOfTeam:\n  is: Link\n  from: Team\n  to: Team\n  reads: \"{from} is part of {to}\"\n  definition: The smaller team is part of the larger team.\n"),
	}
}

// withOrg makes the library depend on @acme/org ^1.2, with the extra keys
// of the manifest of @acme/org, and applies the other changes.
func withOrg(manifest string, changes ...[3]string) [][3]string {
	out := append(orgPackage(manifest), replace(libManifest, "rdfNamespace: library\n", "rdfNamespace: library\ndependsOn:\n  \"@acme/org\": ^1.2\n"))
	return append(out, changes...)
}
