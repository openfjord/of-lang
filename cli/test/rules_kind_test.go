// SPDX-License-Identifier: Apache-2.0

package test

// referenceBook is a kind that extends Book.
const referenceBook = `ReferenceBook:
  is: Kind
  extends: Book
  definition: A book that stays in the reading room.
`

// lentIn is the inverse name of lentBook.
var lentIn = replace(libDefs, "  reads: \"{from} is for {to}\"\n", "  reads: \"{from} is for {to}\"\n  inverse: lentIn\n")

// withField adds a field to Book, with its schema indented under its name.
func withField(name, schema string) [3]string {
	return replace(libDefs, "    title: { type: string }\n", "    title: { type: string }\n    "+name+":\n"+schema)
}

// bookFact adds a book to the file of facts, with its fields.
func bookFact(fields string) [3]string {
	return replace(libFacts, "member/ana:", "book/emma:\n  is: Fact\n  kind: Book\n  fields:\n    title: Emma\n"+fields+"\nmember/ana:")
}

// badges is a union of two kinds that extend Member, and the derivatives
// that can make a member both.
const badges = `VipMember:
  is: Kind
  extends: Member
  definition: A member who gets new books first.

HonoraryMember:
  is: Kind
  extends: Member
  definition: A member whom the library honors.

Badge:
  is: Kind
  definition: The one mark of a member that the desk shows.
  oneOf: [VipMember, HonoraryMember]

everyMemberIsVip:
  is: Rule
  type: derivative
  says: Each member gets new books first.
  match:
    - kind: { name: Member, as: $member }
  derive:
    - node: $member
      becomes: VipMember
`

const everyMemberIsHonorary = `everyMemberIsHonorary:
  is: Rule
  type: derivative
  says: The library honors each member.
  match:
    - kind: { name: Member, as: $member }
  derive:
    - node: $member
      becomes: HonoraryMember
`

// reservesBook is a link that starts at the union Reader.
const reservesBook = `reservesBook:
  is: Link
  from: Reader
  to: Book
  reads: "{from} reserves {to}"
  definition: The reader asks the desk to keep the book for them.
`

// Cases for the rules of kinds, fields and value types
// (language/reference/kind.md).
var kindRuleCases = []ruleCase{
	breaks("KD1", "kind without a definition", "check",
		"Shelf needs definition: (KD1)",
		addDef("Shelf:\n  is: Kind\n")),
	keeps("KD1", "kind with a definition", "check",
		addDef("Shelf:\n  is: Kind\n  definition: A shelf in the reading room.\n")),

	breaks("KD2", "kind that extends a link", "check",
		"lentBook is a Link, not a Kind (KD2)",
		addDef("Shelf:\n  is: Kind\n  extends: lentBook\n  definition: A shelf.\n")),
	breaks("KD2", "kind that extends itself through another kind", "check",
		"Novel extends itself through Story (KD2)",
		addDef("Novel:\n  is: Kind\n  extends: Story\n  definition: A long story.\n\nStory:\n  is: Kind\n  extends: Novel\n  definition: A told story.\n")),
	breaks("KD2", "kind that extends itself", "check",
		"Novel extends itself through Novel (KD2)",
		addDef("Novel:\n  is: Kind\n  extends: Novel\n  definition: A long story.\n")),
	keeps("KD2", "kind that extends a kind", "check",
		addDef(referenceBook)),

	keeps("KD3", "narrower kind with the fields and counts of the broader kind", "run examples/busy-week.of.yaml",
		addDef(referenceBook+"\nShortLoan:\n  is: Kind\n  extends: Loan\n  definition: A loan of one day.\n"),
		replace(libFacts, "use: [Book, Member, Loan,", "use: [Book, ReferenceBook, ShortLoan, Member, Loan,"),
		replace(libFacts, "member/ana:", "book/atlas:\n  is: Fact\n  kind: ReferenceBook\n  fields:\n    title: Atlas\n\nloan/2:\n  is: Fact\n  kind: ShortLoan\n  links:\n    lentBook: book/atlas\n    borrowedBy: member/ana\n\nmember/ana:")),

	breaks("KD13", "narrower kind that declares a field of the broader kind", "check",
		"ReferenceBook declares title, which it already has from a kind it extends; put a stricter rule in a constraint (KD13)",
		addDef(referenceBook+"  fields:\n    title: { type: string, maxLength: 30 }\n")),
	keeps("KD13", "narrower kind with a field of its own", "check",
		addDef(referenceBook+"  fields:\n    room: { type: string }\n")),

	breaks("KD14", "docs that names a kind", "check",
		"Member is a Kind, not a Doc (KD14)",
		replace(libDefs, "  definition: A person with a library card.\n", "  definition: A person with a library card.\n  docs: [Member]\n")),
	breaksAs("KD14", "FL9", "docs that names nothing", "check",
		"Rules is not defined in this file or imported (FL9)",
		replace(libDefs, "  definition: A person with a library card.\n", "  definition: A person with a library card.\n  docs: [Rules]\n")),
	keeps("KD14", "docs that names a Doc", "check",
		append(docFiles, replace(libDefs, "  definition: A person with a library card.\n", "  definition: A person with a library card.\n  docs: [LendingRules]\n"))...),

	breaks("KD15", "count of a link that starts at another kind", "check",
		"Loan counts hasBorrowed, which starts at Member, and Loan is not a Member (KD15)",
		replace(libDefs, "    lentBook: exactly 1\n", "    lentBook: exactly 1\n    hasBorrowed: at most 1\n")),
	breaks("KD15", "count of an inverse name that ends at another kind", "check",
		"Member counts lentIn, which ends at Book, and Member is not a Book (KD15)",
		lentIn, replace(libDefs, "  definition: A person with a library card.\n", "  definition: A person with a library card.\n  links:\n    lentIn: at most 1\n")),
	breaks("KD15", "count of a name that is not a link", "check",
		"Book is a Kind, not a Link (KD15)",
		replace(libDefs, "    lentBook: exactly 1\n", "    lentBook: exactly 1\n    Book: at most 1\n")),
	keeps("KD15", "counts of a link and of an inverse name", "check",
		lentIn, replace(libDefs, "    title: { type: string }\n", "    title: { type: string }\n  links:\n    lentIn: at most 1\n")),
	keeps("KD15", "count of a link that starts at a broader kind", "check",
		addDef(referenceBook+"\nShortLoan:\n  is: Kind\n  extends: Loan\n  definition: A loan of one day.\n  links:\n    borrowedBy: exactly 1\n")),

	breaks("KD16", "count that is a word", "check",
		`the count of lentBook is "one"; a count is exactly N, at least N, at most N or none, where N is 1 or more (KD16)`,
		replace(libDefs, "lentBook: exactly 1", "lentBook: one")),
	breaks("KD16", "count of zero", "check",
		`the count of lentBook is "at least 0"; a count is exactly N, at least N, at most N or none, where N is 1 or more (KD16)`,
		replace(libDefs, "lentBook: exactly 1", "lentBook: at least 0")),
	keeps("KD16", "counts of each form", "check",
		replace(libDefs, "    lentBook: exactly 1\n", "    lentBook: at least 1\n    borrowedBy: at most 1\n"),
		replace(libDefs, "  definition: A person with a library card.\n", "  definition: A person with a library card.\n  links:\n    hasBorrowed: none\n")),

	rejects("KD17", "loan without a book", "run examples/busy-week.of.yaml",
		"Loan.lentBook: loan/2 is for a Book: a Loan needs exactly 1, and loan/2 has 0",
		replace(libFacts, "member/ana:", "loan/2:\n  is: Fact\n  kind: Loan\n  links:\n    borrowedBy: member/ana\n\nmember/ana:")),
	rejects("KD17", "count of a derived link", "run examples/busy-week.of.yaml",
		"Member.hasBorrowed: member/ana has borrowed a Book: a Member needs none, and member/ana has 1",
		replace(libDefs, "  definition: A person with a library card.\n", "  definition: A person with a library card.\n  links:\n    hasBorrowed: none\n")),
	keeps("KD17", "loan with one book", "run examples/busy-week.of.yaml"),

	breaks("KD18", "narrower kind with a wider count", "check",
		"ShortLoan has at most 2 of lentBook, but Loan has exactly 1; a narrower kind only makes a count stricter (KD18)",
		addDef("ShortLoan:\n  is: Kind\n  extends: Loan\n  definition: A loan of one day.\n  links:\n    lentBook: at most 2\n")),
	breaks("KD18", "listed kind with a wider count than its union", "check",
		"Member has at most 5 of reservesBook, but Reader has at most 3; a narrower kind only makes a count stricter (KD18)",
		addDef(readerUnion+"  links:\n    reservesBook: at most 3\n\n"+reservesBook),
		replace(libDefs, "  definition: A person with a library card.\n", "  definition: A person with a library card.\n  links:\n    reservesBook: at most 5\n")),
	keeps("KD18", "narrower kind with a stricter count", "check",
		addDef(readerUnion+"  links:\n    reservesBook: at most 3\n\n"+reservesBook),
		replace(libDefs, "  definition: A person with a library card.\n", "  definition: A person with a library card.\n  links:\n    reservesBook: at most 2\n")),

	breaks("KD19", "union with a count of a link that a listed kind cannot have", "check",
		"Reader counts hasBorrowed, which starts at Member, and PartnerLibrary is not a Member (KD19)",
		addDef(readerUnion+"  links:\n    hasBorrowed: at most 3\n")),
	keeps("KD19", "union with a count of its own link", "check",
		addDef(readerUnion+"  links:\n    reservesBook: at most 3\n\n"+reservesBook)),

	breaks("KD7", "union of one kind", "check",
		"oneOf of Reader lists one kind; a union lists two or more (KD7)",
		addDef("Reader:\n  is: Kind\n  definition: Anyone who can take a loan.\n  oneOf: [Member]\n")),
	breaks("KD7", "union of a kind and a kind that extends it", "check",
		"Shelved lists ReferenceBook and Book, but ReferenceBook extends Book, so a thing would be two listed kinds (KD7)",
		addDef(referenceBook+"\nShelved:\n  is: Kind\n  definition: A thing on a shelf.\n  oneOf: [Book, ReferenceBook]\n")),
	breaks("KD7", "union that lists a link", "check",
		"lentBook is a Link, not a Kind (KD7)",
		addDef("Reader:\n  is: Kind\n  definition: Anyone who can take a loan.\n  oneOf: [Member, lentBook]\n")),
	keeps("KD7", "union of two kinds", "check",
		addDef(readerUnion)),

	breaks("KD8", "union with fields", "check",
		"Reader is a union, so it has no fields; its listed kinds keep their own (KD8)",
		addDef(readerUnion+"  fields:\n    card: { type: string }\n")),
	keeps("KD8", "union without fields, with listed kinds that have fields", "check",
		addDef(readerUnion),
		replace(libDefs, "  definition: A person with a library card.\n", "  definition: A person with a library card.\n  fields:\n    card: { type: string, optional: true }\n")),

	breaks("KD9", "kind that extends a union", "check",
		"Student extends Reader, which is a union; no kind extends a union (KD9)",
		addDef(readerUnion+"\nStudent:\n  is: Kind\n  extends: Reader\n  definition: A reader who studies.\n")),
	keeps("KD9", "kind that extends a listed kind", "check",
		addDef(readerUnion+"\nStudent:\n  is: Kind\n  extends: Member\n  definition: A member who studies.\n")),

	breaks("KD10", "fact of a union kind", "check",
		"Reader is a union; a fact names one of its listed kinds (KD10)",
		addDef(readerUnion),
		replace(libFacts, "use: [Book, Member,", "use: [Book, Reader, Member,"),
		replace(libFacts, "member/ana:", "reader/zoe:\n  is: Fact\n  kind: Reader\n\nmember/ana:")),
	breaks("KD10", "derivative that becomes a union kind", "check",
		"Reader is a union; becomes names one of its listed kinds (KD10)",
		addDef(readerUnion+`
everyMemberIsAReader:
  is: Rule
  type: derivative
  says: Each member is a reader.
  match:
    - kind: { name: Member, as: $member }
  derive:
    - node: $member
      becomes: Reader
`)),
	keeps("KD10", "fact of a listed kind, linked as the union", "check",
		addDef(readerUnion+"\n"+reservesBook),
		replace(libFacts, "use: [Book, Member, Loan, lentBook, borrowedBy]", "use: [Book, Member, Loan, lentBook, borrowedBy, reservesBook]"),
		replace(libFacts, "member/ana:\n  is: Fact\n  kind: Member\n", "member/ana:\n  is: Fact\n  kind: Member\n  links:\n    reservesBook: book/dune\n")),

	breaks("KD11", "member that derivatives make two listed kinds", "run examples/busy-week.of.yaml",
		"member/ana is a Badge, so it must be exactly one of its kinds, but it is VipMember and HonoraryMember (KD11)",
		addDef(badges+"\n"+everyMemberIsHonorary)),
	keeps("KD11", "member that a derivative makes one listed kind", "run examples/busy-week.of.yaml",
		addDef(badges)),

	breaks("KD12", "union that extends a kind", "check",
		"Reader is a union, so it extends no kind (KD12)",
		addDef(readerUnion+"  extends: Book\n")),
	keeps("KD12", "union without extends", "check",
		addDef(readerUnion)),

	breaks("FD1", "field with an unknown keyword", "check",
		"unique is not a schema keyword the language uses (FD1)",
		withField("isbn", "      type: string\n      unique: true\n")),
	breaksAs("FD1", "FL9", "field of a type that is not imported", "check",
		"Isbn is not defined in this file or imported (FL9)",
		withField("isbn", "      type: Isbn\n")),
	breaks("FD1", "enum that is not a list", "check",
		"enum is a list of allowed values (FD1)",
		withField("genre", "      enum: fiction\n")),
	breaks("FD1", "minLength that is not a whole number", "check",
		"minLength must be a whole number of zero or more (FD1)",
		withField("isbn", "      type: string\n      minLength: -1\n")),
	keeps("FD1", "field with each keyword", "check",
		withField("isbn", "      type: string\n      pattern: \"^[0-9]{13}$\"\n      minLength: 13\n      maxLength: 13\n      optional: true\n"),
		withField("pages", "      type: integer\n      minimum: 1\n      maximum: 5000\n      optional: true\n"),
		withField("genre", "      enum: [fiction, history]\n      default: fiction\n"),
		withField("printed", "      type: string\n      format: date\n      optional: true\n"),
		withField("tags", "      type: array\n      items: { type: string }\n      optional: true\n"),
		withField("shelf", "      type: object\n      properties:\n        room: { type: string }\n        row: { type: integer, optional: true }\n      optional: true\n"),
		withField("kindOfBook", "      const: book\n      optional: true\n"),
		withField("binding", "      oneOf:\n        - { type: string, enum: [paper, cloth] }\n        - { type: integer }\n      optional: true\n")),

	breaks("FD2", "field with required", "check",
		"required is not part of the language: every field and part is required unless it says optional: true (FD2)",
		withField("isbn", "      type: string\n      required: [isbn]\n")),
	breaks("FD2", "field with anyOf", "check",
		"anyOf is not part of the language: only oneOf combines schemas; put other logic in a constraint (FD2)",
		withField("isbn", "      anyOf:\n        - { type: string }\n        - { type: integer }\n")),
	breaks("FD2", "field with additionalProperties", "check",
		"additionalProperties is not part of the language: parts that are not listed are always rejected (FD2)",
		withField("shelf", "      type: object\n      properties:\n        room: { type: string }\n      additionalProperties: false\n")),
	keeps("FD2", "field with oneOf", "check",
		withField("binding", "      oneOf:\n        - { type: string }\n        - { type: integer }\n      optional: true\n")),

	breaks("FD4", "pattern that is not a regular expression", "check",
		`pattern "[0-9" is not a valid regular expression`,
		withField("isbn", "      type: string\n      pattern: \"[0-9\"\n")),
	breaks("FD4", "format that the language does not have", "check",
		`format "email" is not one of date, date-time, duration, uri (FD4)`,
		withField("contact", "      type: string\n      format: email\n")),
	keeps("FD4", "pattern and each format", "check",
		withField("isbn", "      type: string\n      pattern: \"^[0-9]{13}$\"\n      optional: true\n"),
		withField("printed", "      type: string\n      format: date\n      optional: true\n"),
		withField("added", "      type: string\n      format: date-time\n      optional: true\n"),
		withField("loanTime", "      type: string\n      format: duration\n      optional: true\n"),
		withField("site", "      type: string\n      format: uri\n      optional: true\n")),

	breaks("FD5", "enum value that the type does not allow", "check",
		"Book.pages: enum value many is not of type integer (FD5)",
		withField("pages", "      type: integer\n      enum: [100, many]\n")),
	breaks("FD5", "default that the field does not allow", "check",
		"Book.pages: default 0 is below the minimum 1 (FD5)",
		withField("pages", "      type: integer\n      minimum: 1\n      default: 0\n")),
	breaks("FD5", "const that the field does not allow", "check",
		"Book.kindOfBook: const \"book\" is longer than 2 characters (FD5)",
		withField("kindOfBook", "      type: string\n      maxLength: 2\n      const: book\n")),
	keeps("FD5", "enum, default and const that the field allows", "check",
		withField("pages", "      type: integer\n      enum: [100, 200]\n      default: 100\n"),
		withField("kindOfBook", "      type: string\n      const: book\n      optional: true\n")),

	breaks("FD6", "field with the value null", "check",
		"there is no null; leave the value out instead (FD6)",
		replace(libFacts, "    title: Dune\n", "    title: null\n")),
	breaks("FD6", "default of null", "check",
		"there is no null; leave the value out instead (FD6)",
		withField("series", "      type: string\n      default: null\n")),
	keeps("FD6", "optional field that a fact leaves out", "check",
		withField("series", "      type: string\n      optional: true\n")),

	breaks("FD7", "choice of oneOf with a default", "check",
		"a choice of oneOf has no default (FD7)",
		withField("binding", "      oneOf:\n        - { type: string, default: paper }\n        - { type: integer }\n")),
	breaks("FD7", "choice of oneOf with optional", "check",
		"a choice of oneOf has no optional (FD7)",
		withField("binding", "      oneOf:\n        - { type: string, optional: true }\n        - { type: integer }\n")),
	breaksAs("FD7", "FC4", "value that matches two choices", "check",
		"matches 2 choices of oneOf, not exactly one",
		withField("binding", "      oneOf:\n        - { type: string }\n        - { type: string, maxLength: 10 }\n      optional: true\n"),
		bookFact("    binding: paper\n")),
	keeps("FD7", "value that matches one choice", "check",
		withField("binding", "      oneOf:\n        - { type: string, enum: [paper, cloth] }\n        - { type: integer }\n      optional: true\n"),
		bookFact("    binding: paper\n")),

	breaks("VT1", "value type without a definition", "check",
		"Isbn needs definition: (VT1)",
		addDef("Isbn:\n  is: ValueType\n  type: string\n")),
	keeps("VT1", "value type with a definition", "check",
		addDef("Isbn:\n  is: ValueType\n  definition: The number of a book.\n  type: string\n")),

	breaks("VT2", "value type named as a built-in type", "check",
		"string is a built-in type and cannot name a value type (VT2)",
		addDef("string:\n  is: ValueType\n  definition: Some text.\n  type: string\n")),
	keeps("VT2", "value type with a name of its own", "check",
		addDef("Isbn:\n  is: ValueType\n  definition: The number of a book.\n  type: string\n")),

	breaks("VT3", "field that widens maxLength", "check",
		"Book.code widens the maxLength of Code; a field may only narrow a value type (VT3)",
		addDef("Code:\n  is: ValueType\n  definition: A short code.\n  type: string\n  maxLength: 10\n"),
		withField("code", "      type: Code\n      maxLength: 20\n")),
	breaks("VT3", "field that widens minimum", "check",
		"Book.pages widens the minimum of Count; a field may only narrow a value type (VT3)",
		addDef("Count:\n  is: ValueType\n  definition: A number of things.\n  type: integer\n  minimum: 1\n  maximum: 100\n"),
		withField("pages", "      type: Count\n      minimum: 0\n")),
	breaks("VT3", "field that widens maximum", "check",
		"Book.pages widens the maximum of Count; a field may only narrow a value type (VT3)",
		addDef("Count:\n  is: ValueType\n  definition: A number of things.\n  type: integer\n  minimum: 1\n  maximum: 100\n"),
		withField("pages", "      type: Count\n      maximum: 200\n")),
	breaks("VT3", "field that widens minLength", "check",
		"Book.code widens the minLength of Code; a field may only narrow a value type (VT3)",
		addDef("Code:\n  is: ValueType\n  definition: A short code.\n  type: string\n  minLength: 2\n"),
		withField("code", "      type: Code\n      minLength: 1\n")),
	breaks("VT3", "field that changes the format", "check",
		"Book.printed widens the format of Day; a field may only narrow a value type (VT3)",
		addDef("Day:\n  is: ValueType\n  definition: A day of the calendar.\n  type: string\n  format: date\n"),
		withField("printed", "      type: Day\n      format: date-time\n")),
	breaksAs("VT4", "FC4", "value that the value type does not allow", "check",
		`"ABCDEFGHIJK" is longer than 10 characters (from Code)`,
		addDef("Code:\n  is: ValueType\n  definition: A short code.\n  type: string\n  maxLength: 10\n"),
		withField("code", "      type: Code\n      optional: true\n"),
		bookFact("    code: ABCDEFGHIJK\n")),
	breaksAs("VT4", "FC4", "value that the narrower field does not allow", "check",
		`"ABCDEF" is longer than 5 characters`,
		addDef("Code:\n  is: ValueType\n  definition: A short code.\n  type: string\n  maxLength: 10\n"),
		withField("code", "      type: Code\n      maxLength: 5\n      optional: true\n"),
		bookFact("    code: ABCDEF\n")),
	keeps("VT4", "value that the value type and the field allow", "check",
		addDef("Code:\n  is: ValueType\n  definition: A short code.\n  type: string\n  maxLength: 10\n"),
		withField("code", "      type: Code\n      maxLength: 5\n      optional: true\n"),
		bookFact("    code: ABC\n")),
	keeps("VT3", "field that narrows a value type", "check",
		addDef("Code:\n  is: ValueType\n  definition: A short code.\n  type: string\n  minLength: 2\n  maxLength: 10\n"),
		withField("code", "      type: Code\n      minLength: 3\n      maxLength: 5\n      optional: true\n"),
		bookFact("    code: ABC\n")),

	breaks("VT6", "field that adds a keyword to a value type with oneOf", "check",
		"Book.binding names Binding, which has oneOf, so it adds only optional or default, not maxLength (VT6)",
		addDef("Binding:\n  is: ValueType\n  definition: How the book is bound.\n  oneOf:\n    - { type: string }\n    - { type: integer }\n"),
		withField("binding", "      type: Binding\n      maxLength: 5\n")),
	keeps("VT6", "field that adds optional to a value type with oneOf", "check",
		addDef("Binding:\n  is: ValueType\n  definition: How the book is bound.\n  oneOf:\n    - { type: string }\n    - { type: integer }\n"),
		withField("binding", "      type: Binding\n      optional: true\n")),
}

// Cases for the rules of links (language/reference/link.md).
var linkRuleCases = []ruleCase{
	breaks("LK1", "link of one word", "check",
		"link lends needs two or more words in lowerCamelCase, such as usesRecipe (LK1)",
		replace(libDefs, "lentBook:\n  is: Link", "lends:\n  is: Link"),
		replace(libDefs, "    lentBook: exactly 1\n", "    lends: exactly 1\n"),
		replace(libDefs, "    - link: lentBook\n", "    - link: lends\n"),
		replace(libFacts, "lentBook", "lends"), replace(libFacts, "lentBook", "lends"),
		replace(libTests, "lentBook", "lends"), replace(libTests, "lentBook", "lends"), replace(libTests, "lentBook", "lends")),
	breaks("LK1", "inverse of one word", "check",
		"inverse loans needs two or more words in lowerCamelCase (LK1)",
		replace(libDefs, "  reads: \"{from} is borrowed by {to}\"\n", "  reads: \"{from} is borrowed by {to}\"\n  inverse: loans\n")),
	breaks("LK1", "link in UpperCamelCase", "check",
		"link HoldsBook needs two or more words in lowerCamelCase, such as usesRecipe (LK1)",
		addDef("HoldsBook:\n  is: Link\n  from: Member\n  to: Book\n  reads: \"{from} holds {to}\"\n  definition: The member has the book at home.\n")),
	keeps("LK1", "link and inverse of two words or more", "check",
		replace(libDefs, "  reads: \"{from} is borrowed by {to}\"\n", "  reads: \"{from} is borrowed by {to}\"\n  inverse: hasLoanOf\n")),

	breaks("LK2", "reads without from", "check",
		"the reads of lentBook must use both {from} and {to} (LK2)",
		replace(libDefs, `reads: "{from} is for {to}"`, `reads: "a loan is for {to}"`)),
	breaks("LK2", "link without reads", "check",
		"lentBook needs reads: (LK2)",
		replace(libDefs, "  reads: \"{from} is for {to}\"\n", "")),
	breaks("LK2", "link without a definition", "check",
		"lentBook needs definition: (LK2)",
		replace(libDefs, "  definition: The book that the loan lends out.\n", "")),
	keeps("LK2", "link with reads and a definition", "check"),

	breaks("LK3", "link from a link", "check",
		"lentBook is a Link, not a Kind (LK3)",
		addDef("holdsBook:\n  is: Link\n  from: lentBook\n  to: Book\n  reads: \"{from} holds {to}\"\n  definition: A thing holds a book.\n")),
	breaksAs("LK3", "FL9", "link to a name that names nothing", "check",
		"Shelf is not defined in this file or imported (FL9)",
		addDef("holdsBook:\n  is: Link\n  from: Member\n  to: Shelf\n  reads: \"{from} holds {to}\"\n  definition: A member holds a shelf.\n")),
	breaks("LK3", "link without to", "check",
		"holdsBook needs to: (LK3)",
		addDef("holdsBook:\n  is: Link\n  from: Member\n  reads: \"{from} holds {to}\"\n  definition: A member holds a book.\n")),
	breaksAs("LK3", "FC5", "fact that links a thing of another kind", "run examples/busy-week.of.yaml",
		"lentBook links loan/1 to member/ana, but member/ana is not a Book (FC5)",
		replace(libFacts, "    lentBook: book/dune\n", "    lentBook: member/ana\n")),
	keeps("LK3", "link between kinds that the file defines and imports", "check",
		newFile("defs/shelf.of.yaml", shelfDefs)),

	breaks("LK4", "link under a link with other ends", "check",
		"lentBook joins Loan to Book, which does not fit under borrowedBy, which joins Loan to Member (LK4)",
		replace(libDefs, "  definition: The book that the loan lends out.\n", "  definition: The book that the loan lends out.\n  under: borrowedBy\n")),
	breaks("LK4", "link under an inverse name", "check",
		"hasLoan is an inverse name; under: names a declared link (LK4)",
		replace(libDefs, "  reads: \"{from} is borrowed by {to}\"\n", "  reads: \"{from} is borrowed by {to}\"\n  inverse: hasLoan\n"),
		addDef("holdsLoan:\n  is: Link\n  from: Member\n  to: Loan\n  reads: \"{from} holds {to}\"\n  definition: The member has the loan.\n  under: hasLoan\n")),
	breaks("LK4", "link under itself through another link", "check",
		"keepsBook is under itself through holdsBook (LK4)",
		addDef("keepsBook:\n  is: Link\n  from: Member\n  to: Book\n  reads: \"{from} keeps {to}\"\n  definition: The member keeps the book.\n  under: holdsBook\n\nholdsBook:\n  is: Link\n  from: Member\n  to: Book\n  reads: \"{from} holds {to}\"\n  definition: The member holds the book.\n  under: keepsBook\n")),
	breaks("LK4", "link under itself", "check",
		"holdsBook is under itself through holdsBook (LK4)",
		addDef("holdsBook:\n  is: Link\n  from: Member\n  to: Book\n  reads: \"{from} holds {to}\"\n  definition: The member holds the book.\n  under: holdsBook\n")),
	keeps("LK4", "link under a link, from a narrower kind", "check",
		addDef("PremiumMember:\n  is: Kind\n  extends: Member\n  definition: A member who pays.\n\nkeepsBook:\n  is: Link\n  from: PremiumMember\n  to: Book\n  reads: \"{from} keeps {to}\"\n  definition: The member keeps the book for a long time.\n  under: hasBorrowed\n")),

	breaks("LK5", "chains between two kinds", "check",
		"hasBorrowed chains, so its to must be its from or a kind that extends it; it joins Member to Book (LK5)",
		replace(libDefs, "  definition: The member took the book home on a loan.\n", "  definition: The member took the book home on a loan.\n  chains: true\n")),
	keeps("LK5", "chains from a kind to a kind that extends it", "check",
		addDef(referenceBook+"\ncitesBook:\n  is: Link\n  from: Book\n  to: ReferenceBook\n  reads: \"{from} cites {to}\"\n  definition: The book refers to the reference book.\n  chains: true\n")),
}
