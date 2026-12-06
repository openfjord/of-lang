// SPDX-License-Identifier: Apache-2.0

package test

// dependOn makes the library depend on a package with a range.
func dependOn(pkg, rng string) [3]string {
	return replace(libManifest, "rdfNamespace: library\n", "rdfNamespace: library\ndependsOn:\n  \""+pkg+"\": "+rng+"\n")
}

// manifestKeys adds keys to the manifest of the library.
func manifestKeys(keys string) [3]string {
	return replace(libManifest, "rdfNamespace: library\n", "rdfNamespace: library\n"+keys)
}

// The docs of the library: one that a Doc names, and one that only it
// refers to.
var docFiles = [][3]string{
	addDef("LendingRules:\n  is: Doc\n  path: file:../docs/lending.md\n"),
	newFile("docs/lending.md", "# Lending\n\nA loan lends [a book](../defs/library.of.yaml#Book). See [the fines](fines.md).\n"),
	newFile("docs/fines.md", "# Fines\n\nA late book costs a fine.\n"),
}

// Cases for the rules of packages (language/reference/package.md).
var packageRuleCases = []ruleCase{
	breaks("PK1", "another folder at the top", "check",
		"the top level of a package holds only the manifest, the lock file, defs/, docs/, examples/ and tests/ (PK1)",
		newFile("notes/todo.md", "notes\n")),
	breaks("PK1", "two manifests", "check",
		"a package has package.yaml or package.yml, not both (PK1)",
		newFile("package.yml", library[libManifest])),
	keeps("PK1", "manifest named package.yml", "check",
		newFile(libManifest, removed),
		newFile("package.yml", library[libManifest])),
	keeps("PK1", "lock file and docs at the top", "check",
		append(docFiles, newFile("package.lock.yaml", "{}\n"))...),
	keeps("PK1", "another folder with no files", "check",
		newFile("notes/", "")),

	breaks("PK4", "manifest without rdfNamespace", "check",
		"the manifest needs rdfNamespace: (PK4)",
		replace(libManifest, "rdfNamespace: library\n", "")),
	breaks("PK4", "manifest with an unknown key", "check",
		"license is not allowed here; allowed: [package version authors rdfNamespace dependsOn exports openFor tags] (PK4)",
		manifestKeys("license: Apache-2.0\n")),
	breaks("PK4", "exports with docs", "check",
		"docs is not allowed here; allowed: [kinds links valueTypes] (PK4)",
		manifestKeys("exports:\n  docs: [LendingRules]\n")),
	keeps("PK4", "manifest with each key", "check",
		withOrg("exports:\n  kinds: [Team]\n", manifestKeys("exports:\n  kinds: [Book]\nopenFor:\n  - extend: Book\ntags:\n  - name: lending\n    description: What the desk needs to lend books.\n"))...),

	breaks("PK5", "version with two numbers", "check",
		`version must be MAJOR.MINOR.PATCH, such as 1.2.3, not "0.1" (PK5)`,
		replace(libManifest, "version: 0.1.0", "version: 0.1")),
	breaks("PK5", "version with a label", "check",
		`version must be MAJOR.MINOR.PATCH, such as 1.2.3, not "1.0.0-beta" (PK5)`,
		replace(libManifest, "version: 0.1.0", "version: 1.0.0-beta")),
	keeps("PK5", "version with numbers of two digits", "check",
		replace(libManifest, "version: 0.1.0", "version: 10.20.30")),

	breaks("PK15", "tag without a description", "check",
		"a tag needs a name and a description (PK15)",
		manifestKeys("tags:\n  - name: lending\n")),
	breaks("PK15", "tag with another key", "check",
		"color is not allowed here; allowed: [name description] (PK15)",
		manifestKeys("tags:\n  - name: lending\n    description: What the desk needs.\n    color: red\n")),
	breaks("PK15", "tag declared twice", "check",
		"the tag lending is declared twice (PK15)",
		manifestKeys("tags:\n  - name: lending\n    description: What the desk needs.\n  - name: lending\n    description: What the desk needs again.\n")),
	keeps("PK15", "two tags", "check",
		manifestKeys("tags:\n  - name: lending\n    description: What the desk needs.\n  - name: stock\n    description: What the buyers need.\n")),

	breaks("PK16", "two lock files", "check",
		"a package has package.lock.yaml or package.lock.yml, not both (PK16)",
		newFile("package.lock.yaml", "{}\n"), newFile("package.lock.yml", "{}\n")),
	keeps("PK16", "lock file named package.lock.yml", "check",
		newFile("package.lock.yml", "{}\n")),

	breaks("PK6", "package name with a capital letter", "check",
		"package name @acme/Library must be lowercase letters, digits and hyphens, with a letter first, and an optional @namespace/ before it (PK6)",
		replace(libManifest, `"@acme/library"`, `"@acme/Library"`)),
	breaks("PK6", "package name that starts with a digit", "check",
		"package name 2library must be lowercase letters, digits and hyphens, with a letter first, and an optional @namespace/ before it (PK6)",
		replace(libManifest, `"@acme/library"`, `"2library"`)),
	keeps("PK6", "package name with digits and hyphens and no namespace", "check",
		replace(libManifest, `"@acme/library"`, `city-library-2`)),

	breaks("PK7", "dependsOn without the namespace", "check",
		"acme/org is not a full package name (PK7)",
		append(orgPackage(""), dependOn("acme/org", "^1.2"))...),
	keeps("PK7", "dependsOn with the full name", "check",
		withOrg("")...),

	breaks("PK9", "dependency that is not there", "check",
		"dependency @acme/stock not found in",
		dependOn("@acme/stock", "^1.0")),
	breaks("PK9", "dependency outside the range", "check",
		"@acme/library needs @acme/org ^1.3, but found version 1.2.0 (PK9)",
		append(orgPackage(""), dependOn("@acme/org", "^1.3"))...),
	breaks("PK9", "range of an unknown form", "check",
		`version range ">=1.2" must be 1.2.3, ^1.2, ^1.2.3, ~1.2 or ~1.2.3 (PK9)`,
		append(orgPackage(""), dependOn("@acme/org", "\">=1.2\""))...),
	keeps("PK9", "dependency in each form of range", "check",
		append(orgPackage(""), dependOn("@acme/org", "~1.2.0"))...),

	breaks("PK10", "packages that depend on each other", "check",
		"packages depend on each other in a circle through @acme/library (PK10)",
		withOrg("dependsOn:\n  \"@acme/library\": ^0.1\n")...),
	keeps("PK10", "dependency that depends on a third package", "check",
		append(withOrg("dependsOn:\n  \"@acme/people\": 1.0.0\n"),
			newFile("../people/package.yaml", "package: \"@acme/people\"\nversion: 1.0.0\nauthors:\n  - People team\nrdfNamespace: people\n"))...),

	breaks("PK11", "export that the package does not define", "check",
		"exports Shelf, which the package does not define (PK11)",
		manifestKeys("exports:\n  kinds: [Shelf]\n")),
	breaks("PK11", "export of the wrong sort", "check",
		"exports Book as a Link, but it is a Kind (PK11)",
		manifestKeys("exports:\n  links: [Book]\n")),
	breaks("PK11", "export of an inverse name", "check",
		"exports hasLoan, an inverse name; export its link borrowedBy, which exports both (PK11)",
		replace(libDefs, "  reads: \"{from} is borrowed by {to}\"\n", "  reads: \"{from} is borrowed by {to}\"\n  inverse: hasLoan\n"),
		manifestKeys("exports:\n  links: [hasLoan]\n")),
	keeps("PK11", "exports of each sort", "check",
		addDef("Title:\n  is: ValueType\n  definition: The title of a book.\n  type: string\n"),
		manifestKeys("exports:\n  kinds: [Book, Member]\n  links: [lentBook]\n  valueTypes: [Title]\n")),

	breaks("PK12", "kind that extends a kind that is not open", "check",
		"Squad extends Team, which package @acme/org does not open with openFor: extend (PK12)",
		withOrg("exports:\n  kinds: [Team]\n", importTeamInDefs, addDef("Squad:\n  is: Kind\n  extends: Team\n  definition: A small team.\n"))...),
	breaks("PK12", "link under a link that is not open", "check",
		"partOfSquad is under memberOfTeam, which package @acme/org does not open with openFor: under (PK12)",
		withOrg("exports:\n  kinds: [Team]\n  links: [memberOfTeam]\n",
			replace(libDefs, "Member:\n", "import:\n  - from: pkg:@acme/org\n    use: [Team, memberOfTeam]\n\nMember:\n"),
			addDef("partOfSquad:\n  is: Link\n  from: Team\n  to: Team\n  reads: \"{from} is a squad of {to}\"\n  definition: The squad is a part of the team.\n  under: memberOfTeam\n"))...),
	breaks("PK12", "derivative that adds a link of another package", "check",
		"memberOfTeam is a link of package @acme/org; a derivative adds only links of its own package (PK12)",
		withOrg("exports:\n  kinds: [Team]\n  links: [memberOfTeam]\n",
			replace(libDefs, "Member:\n", "import:\n  - from: pkg:@acme/org\n    use: [Team, memberOfTeam]\n\nMember:\n"),
			addDef("teamIsPartOfItself:\n  is: Rule\n  type: derivative\n  says: Each team is part of itself.\n  match:\n    - kind: { name: Team, as: $team }\n  derive:\n    - link: memberOfTeam\n      from: $team\n      to:   $team\n"))...),
	keeps("PK12", "kind that extends a kind that is open, and a link to it", "check",
		withOrg("exports:\n  kinds: [Team]\nopenFor:\n  - extend: Team\n", importTeamInDefs,
			addDef("Squad:\n  is: Kind\n  extends: Team\n  definition: A small team.\n\nrunsDesk:\n  is: Link\n  from: Member\n  to: Team\n  reads: \"{from} runs the desk of {to}\"\n  definition: The member runs the lending desk for the team.\n"))...),

	breaks("PK13", "openFor extend of a name that is not a kind", "check",
		"openFor: extend names lentBook, which is not a kind of the package (PK13)",
		manifestKeys("openFor:\n  - extend: lentBook\n")),
	breaks("PK13", "openFor under of a name that is not a link", "check",
		"openFor: under names Book, which is not a link of the package (PK13)",
		manifestKeys("openFor:\n  - under: Book\n")),
	breaks("PK13", "openFor extend of a union", "check",
		"openFor: extend names Reader, which is a union; no kind extends a union (PK13)",
		addDef(readerUnion), manifestKeys("openFor:\n  - extend: Reader\n")),
	breaks("PK13", "extension point with both keys", "check",
		"an extension point is either extend: a kind or under: a link (PK13)",
		manifestKeys("openFor:\n  - extend: Book\n    under: lentBook\n")),
	keeps("PK13", "openFor of a kind and a link", "check",
		manifestKeys("openFor:\n  - extend: Book\n  - under: lentBook\n")),

	breaks("PK17", "no authors", "check",
		"authors lists one author or more (PK17)",
		replace(libManifest, "  - Ana Lima <ana@acme.example>\n", "  []\n")),
	breaks("PK17", "author without a name", "check",
		"must be a name, then an optional <email>, then an optional (web address) (PK17)",
		replace(libManifest, "Ana Lima <ana@acme.example>", "<ana@acme.example>")),
	breaks("PK17", "email without an at sign", "check",
		`"ana" is not an email address (PK17)`,
		replace(libManifest, "<ana@acme.example>", "<ana>")),
	breaks("PK17", "web address that is not absolute", "check",
		`"acme.example/ana" is not an absolute web address (PK17)`,
		replace(libManifest, "<ana@acme.example>", "(acme.example/ana)")),
	breaks("PK17", "author with an unknown key", "check",
		"role is not allowed here; allowed: [name email url] (PK17)",
		replace(libManifest, "  - Ana Lima <ana@acme.example>\n", "  - name: Ana Lima\n    role: editor\n")),
	keeps("PK17", "authors in each form", "check",
		replace(libManifest, "  - Ana Lima <ana@acme.example>\n", "  - name: Ana Lima\n    email: ana@acme.example\n    url: https://acme.example/ana\n  - Ben Okafor (https://acme.example/ben)\n  - Cleo\n  - Dan <dan@acme.example> (https://acme.example/dan)\n")),

	breaksAs("DC1", "DC2", "link with a path from the top of the package", "check",
		"docs/fines.md does not exist (DC2)",
		append(docFiles, replace("docs/lending.md", "See [the fines](fines.md).", "See [the fines](docs/fines.md)."))...),
	keeps("DC1", "links with paths relative to the doc", "check", docFiles...),

	breaksAs("DC6", "PK11", "export of a doc", "check",
		"exports LendingRules as a Kind, but it is a Doc (PK11)",
		append(docFiles, manifestKeys("exports:\n  kinds: [LendingRules]\n"))...),
	keeps("DC6", "doc that the package does not export", "check",
		append(docFiles, manifestKeys("exports:\n  kinds: [Book]\n"))...),

	breaksAs("PK8", "FL2", "kind with authors of its own", "check",
		"authors is not allowed here; allowed: [is definition extends oneOf examples notExamples fields links id tags docs] (FL2)",
		replace(libDefs, "  definition: A person with a library card.\n", "  definition: A person with a library card.\n  authors: [Ben Okafor]\n")),
	keeps("PK8", "authors in the manifest only", "check"),

	breaks("DC2", "link to a file that does not exist", "check",
		"fees.md does not exist (DC2)",
		append(docFiles, replace("docs/fines.md", "costs a fine.", "costs a [fine](fees.md)."))...),
	breaks("DC2", "link to a statement that the file does not have", "check",
		"../defs/library.of.yaml has no statement Shelf (DC2)",
		append(docFiles, replace("docs/fines.md", "costs a fine.", "costs a fine. See [shelves](../defs/library.of.yaml#Shelf)."))...),
	keeps("DC2", "links and an embed", "check",
		append(docFiles, replace("docs/fines.md", "costs a fine.", "costs a fine.\n\n![](../defs/library.of.yaml#Loan)\n\n![](../defs/library.of.yaml)\n"))...),

	breaks("DC3", "doc without path", "check",
		"doc LendingRules needs path: (DC3)",
		addDef("LendingRules:\n  is: Doc\n")),
	breaks("DC3", "path without file:", "check",
		"path of LendingRules starts with file: (DC3)",
		addDef("LendingRules:\n  is: Doc\n  path: ../docs/lending.md\n"), newFile("docs/lending.md", "# Lending\n")),
	breaks("DC3", "path to a file that is not Markdown", "check",
		"../docs/lending.txt is not a Markdown file (.md) (DC3)",
		addDef("LendingRules:\n  is: Doc\n  path: file:../docs/lending.txt\n"), newFile("docs/lending.txt", "Lending\n")),
	breaks("DC3", "path to a file outside docs", "check",
		"lending.md is not in the docs/ folder of the package (DC3)",
		addDef("LendingRules:\n  is: Doc\n  path: file:lending.md\n"), newFile("defs/lending.md", "# Lending\n")),
	breaks("DC3", "path to a file that does not exist", "check",
		"../docs/nope.md does not exist (DC3)",
		addDef("LendingRules:\n  is: Doc\n  path: file:../docs/nope.md\n")),
	keeps("DC3", "doc with a path", "check", docFiles...),

	breaks("DC4", "two docs with one file", "check",
		"LendingRules and LendingAgain name the same file (DC4)",
		append(docFiles, addDef("LendingAgain:\n  is: Doc\n  path: file:../docs/lending.md\n"))...),
	keeps("DC4", "two docs with two files", "check",
		append(docFiles, addDef("Fines:\n  is: Doc\n  path: file:../docs/fines.md\n"))...),

	breaks("DC5", "doc that nothing names", "check",
		"no Doc names this file, and no other doc refers to it (DC5)",
		append(docFiles, newFile("docs/hours.md", "# Hours\n"))...),
	keeps("DC5", "doc that only a doc refers to", "check", docFiles...),
}

// importTeamInDefs makes the definitions of the library import Team from
// @acme/org.
var importTeamInDefs = replace(libDefs, "Member:\n", "import:\n  - from: pkg:@acme/org\n    use: [Team]\n\nMember:\n")

// readerUnion is a union of the library: a reader is a member or a library
// that borrows books.
const readerUnion = `PartnerLibrary:
  is: Kind
  definition: A library that borrows books from this one.

Reader:
  is: Kind
  definition: Anyone who can take a loan.
  oneOf: [Member, PartnerLibrary]
`
