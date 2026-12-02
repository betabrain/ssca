#import "lib.typ": ac, acref, adr

= Acceptance criteria <acceptance>

Each criterion is one observable behaviour, labelled with its id. Every test verifies exactly one criterion and carries its id right after the prefix of its name (`Test_<id>_Name`, `Fuzz_<id>_Name`); several tests may share an id. `make id` mints a new id; `make paired` checks the pairing (#adr("0018")). The criteria of the requirements come first, one section each; then those of the decisions, one section per decision record.

== A test loads a whole module, test files included <req-load>

Load reads a whole module: every package of it, with its in-package and external test files, type-checked as `go test` builds them, for the build configurations the test declares. It is decided in #adr("0002"), #adr("0003"), #adr("0007") and #adr("0008").

#ac("y2bs1kbj27")[Load loads every package of the module: in its root and in every directory below it but those named testdata, starting with . or \_, and those holding a nested module, each skipped with everything below it; every package found is loaded with its non-test, in-package test and external test files.]

#ac("gdvwrz8xx5")[A file of a directory the walk lists that no declared build configuration builds by its constraints is refused, a \_test.go file included: one behind \/\/go:build ignore, one behind a tag no configuration sets, cgo among them, which every configuration turns off, and one for a GOOS or GOARCH no configuration targets by its name (a\_plan9.go, a\_mips.go). The load fails, its LoadError listing each such file at its first line and column: file:1:1: no declared build configuration builds it \[Unbuilt\]. A file a configuration leaves out only because it imports C is not refused as unbuilt: it is read and refused at its import of C (#acref("b4g568596y")). The refusal of a file whose \/\/go:build line is ignore alone is left out where an OptOut of Ignored names the file (#acref("da137vcntw")); every other file that no declared configuration builds is refused with no opt-out.]

#ac("da137vcntw")[OptOut(Ignored, file, reason) leaves out the \[Unbuilt\] refusal of the one file it names, by the import path of its directory's package joined with the file's name by a slash, as the other opt-outs name packages by import path (x\/tool\/gen.go for tool\/gen.go of module x, x\/gen.go for a file in its root), where the file's \/\/go:build line is ignore alone, as a generator script that go run runs has it: the file stays in no build, so no rule reads it, the package main, package-level var and undocumented function of such a script beside another package included. A second such script, in another directory, is still refused; with an opt-out of each, the Load returns no error.]

#ac("pxstpw8dmz")[An OptOut of Ignored is stale (#acref("vc09783pzr")) where the file it names has no \/\/go:build ignore: a file that every configuration builds, and one that another constraint leaves out (\/\/go:build linux under Build("darwin\/arm64")), whose \[Unbuilt\] refusal stands; and where a declared configuration builds the file, Build("linux\/amd64", "ignore") beside Build("linux\/amd64"), the file gen.go in the root of module m: OptOut(Ignored, "m\/gen.go", "reason"): stale: Load refuses nothing of Ignored in m\/gen.go.]

#ac("zd0kk22kre")[An OptOut of Ignored whose scope names no file of a directory the module's walk lists fails the Load, a problem for each, named by no position: a path where no file lies, the file's path relative to the module's root (tool\/gen.go) and a path below no package path of the module (other\/gen.go in module m) among them, OptOut(Ignored, "scope", "reason"): its scope names no file of the module; a directory, its scope names a directory, not a file; and a file of a directory the walk skips, testdata or a nested module's, its scope names a file of no directory the module's walk lists.]

#ac("rea48dda8e")[Load() loads the module the test runs in: the one whose root is the nearest directory at or above the directory the test runs in that holds a go.mod, so that a test inside a nested module loads the nested module; from a directory below the root, the files are named relative to that directory.]

#ac("y26v6qng1w")[Below the module's root, a directory named vendor is skipped, as go does.]

#ac("y8ptgg1q24")[An import belongs to the module only when it is the module's path or a path below it: in module str, strings is a package of the standard library.]

#ac("bc3g3b94fw")[A load whose files do not parse reports their syntax errors, each once, and nothing that only follows from the files it could not parse: neither in the package that holds them, whose files that parse are not type-checked, nor at an import of that package by another package of the module, which reports nothing.]

#ac("j2k35tqnp4")[A package whose directory holds only external test files is named by them, without the \_test suffix.]

#ac("m5kyshp794")[An external test file that imports a package of the module which itself imports the package under test loads as go test builds it: that package is type-checked anew against the package under test with its in-package test files, so that a value of the package under test's type passes between them.]

#ac("bn0x5brs23")[An import of a path below the module's path whose directory lies in a nested module (a directory between the module's root and the package that holds a go.mod) fails the load, naming the position of the import and the nested module's go.mod, as go build does not resolve it in the module.]

#ac("mr3vs6dzjp")[An import of an internal package that Go's rule forbids fails the load, naming the position of the import: every internal package of the standard library, and an internal package of the module imported from outside the tree rooted at the parent of its last internal element; one imported from inside that tree, by a non-test, in-package test or external test file, loads.]

#ac("dmy929dzcg")[Code that does not parse or type-check, and an import that is neither in the standard library, nor in the module, nor in a module its go.mod requires, fail the load, naming the position of each error; so does a module that holds no package, naming the module.]

#ac("rw6rc7vkz5")[An in-package or external test file that imports a package neither of the standard library, nor of the module, nor of a module its go.mod requires (a third-party assertion module such as testify, not required) fails the load, naming the position of each such import.]

#ac("s38pzj0m7k")[A package of a module that go.mod requires, by a require line or in a require block, loads as an empty package for which Load reads no file: the module's files that import it, non-test and test files alike, load and type-check, and a condition judges the module's own code as before: NotCall reports a forbidden standard-library call written beside the uses of the required package, and nothing else.]

#ac("b4pvakpn1q")[An import of a required package without a name of its own takes the name goimports assumes: the last element of its path that is not a version, v and what strconv.Atoi reads as a number (v0, v1, v01 and v2 alike), without a go- prefix, cut at its first character that cannot be in an identifier: example.com\/go-dep\/v2 is dep, example.com\/yaml.v3 is yaml, example.com\/foo\/v1 is foo.]

#ac("c1b6rwxc1z")[Below the module's root, the directories that go.mod's ignore directives name, by ignore lines and in ignore blocks, are skipped with everything below them, as go does: a path that starts with .\/ names one directory relative to the module's root, any other path every directory of the module whose path ends in it (ignore deep skips a\/deep and b\/deep, not deepx).]

#ac("d7tm3ehw8b")[go.mod is read with a parenthesis as a token of its own, as go reads it: require( opens a require block as require ( does, and the modules it lists are required.]

#ac("cm04w378mx")[A go.mod that names no module path fails the load, naming the go.mod: \<go.mod\>: no module line, for one without a module line, one whose module line has no path, and one whose module line has two; a go.mod that cannot be read, such as a directory named go.mod, fails it with read \<go.mod\>: and the reason.]

#ac("gr0p5zdrg6")[An in-package test file that imports a package of the module which imports the package under test, directly or through other packages of the module, fails the load, naming the position of the import, as go test rejects it: an import cycle is not allowed in test.]

#ac("f11z8fhgz6")[An import of cmd or of a path below it fails the load, naming the position of the import, as go build rejects it: GOROOT\/src\/cmd holds the go command's own module, whose packages (cmd\/gofmt, cmd\/vendor\/golang.org\/x\/mod\/semver) a module cannot import, and none of them counts as a package of the standard library.]

#ac("eghn0c5r6w")[An import whose path go rejects as malformed, as golang.org\/x\/mod's module.CheckImportPath rejects it before go looks for the package, fails the load, naming the position of the import and why, and no file is read for it: an element that is empty, . or .., ends in a dot, holds a character other than ASCII letters, digits and -.\_\~+, is a name Windows reserves or ends in a tilde and digits; a leading dash, a double or a trailing slash. m\/..\/outside reads nothing outside the module m.]

#ac("h4cgeh29ps")[An import of a package main of the module from another directory fails the load, naming the position of the import, as go build rejects it: import "m\/tool" is a program, not an importable package. The external test of a command, in the command's own directory, imports it and loads. A package of the module that the load reaches only through an import, in a directory its walk skips, is judged by its non-test files alone, as go builds it.]

#ac("q8p6veqn4p")[A file that dot-imports a package of a module go.mod requires loads: a name it uses that its package does not declare is left without a type, as the required package may declare it, and the report of it as undefined is dropped, in that file alone; an undefined name in a file without such an import still fails the load.]

#ac("nqtvdxyge3")[An import of a package of a module go.mod requires that its file uses nothing of fails the load, naming the position of the import, as go build reports it: "example.com\/dep" imported and not used, and, for an import whose name is not the one assumed for the package, "example.com\/dep" imported as d and not used. A blank import and a dot import, whose use cannot be told, load.]

#ac("yhcz9swcac")[A function declared without a body fails the load, naming its position, as go build rejects it (missing function body), in every package the load reads and in an external test package, whatever other files its directory holds and whatever directives its file holds, but a function that a \/\/go:wasmimport directive imports: the assembly and the \/\/go:linkname that could give it a body are refused (#acref("f86m9mc7f7"), #acref("ye2tt6sza1")), and the load fails on both. A func init or a generic function without a body is the type-checker's to report, in any package.]

#ac("zre6b13wj3")[Two packages of a load whose import paths differ only in case fail it, as go build rejects them: case-insensitive import collision: "m\/sub" and "m\/Sub". On a file system that ignores case, one directory imported by two such paths is two such packages.]

#ac("fby4c519m3")[Load(Module(dir)) loads the module whose root is dir, relative to the directory the test runs in or absolute. A dir below a module's root fails the load, naming dir and the root above it; so do a dir that does not exist, a file, and a dir with no go.mod in it or in any directory above it, each naming dir.]

#ac("s3fc7sq0x3")[Load() run where neither the directory the test runs in nor any directory above it holds a go.mod fails the load, naming the directory it started from: no go.mod in . or any directory above it.]

#ac("wfq2e7jwn5")[Load without a Build option loads for the host's build configuration alone, as go\/build's default context gives it, cgo off: a file built only for the host's GOOS and GOARCH (a\_\<GOOS\>\_\<GOARCH\>.go) is loaded and judged, and a file built only for plan9 is refused.]

#ac("yeweks7pdq")[The build configurations a Load declares by Build(target, tags...) replace the host's: Load(Build("plan9\/386")) of a module holding a.go, a\_plan9.go, a\_linux.go and a\_darwin.go refuses a\_darwin.go and a\_linux.go, whatever the host, and nothing else.]

#ac("p1gcns9twm")[With several build configurations declared, each is type-checked on its own and a rule judges the union: under Build("linux\/amd64") and Build("darwin\/arm64"), a selection of a module holding a.go, x\_linux.go and x\_darwin.go holds the files of both, and a violation in a.go, which both build, is reported once.]

#ac("vwze5v3j9k")[Build's tags are set in its configuration alone: of a module holding a file behind \/\/go:build integration and one behind \/\/go:build ignore, Build("linux\/amd64", "integration") loads the first and refuses the second, Build("linux\/amd64", "ignore") loads the second and refuses the first, and Build("linux\/amd64") refuses both.]

#ac("ms5pzw2674")[With several build configurations declared, each problem of parsing or type-checking names after it the configurations that found it, (in darwin\/arm64; linux\/amd64), in the order of their target and tags, a configuration's tags written as -tags=a,b; a problem that several find at one position is listed once: a type error in a.go, which both build, names both, and one in x\_linux.go names linux\/amd64 alone.]


== Load refuses what could circumvent its rules <req-circumvent>

Code that no Go file shows, and a reference no rule can see, would let a rule pass on code it never saw. Load refuses files that import `C`, assembly and the other sources `go build` hands to another tool, `//go:linkname`, `unsafe`, and calls through `reflect` by name, always, in non-test and test files alike (#adr("0012")), with no opt-out but for `unsafe`, which `OptOut(Unsafe, file, reason)` takes off for one file (#adr("0020")). Each refusal is a problem of the `LoadError`, `file:line:col: detail [Rule]`. A file the load reads is a non-test, in-package test or external test file of a package in a directory the walk lists, or a non-test file of a package of the module that those import from a directory the walk skips, under any declared build configuration; a package's directory is such a directory that holds a `.go` file.

#ac("b4g568596y")[A file the load reads that imports C, an in-package or external \_test.go file included, is read whatever cgo says, though every configuration turns cgo off, and refused at the path of its import of C: file:line:col: imports C, which cgo would build with code no rule reads \[Cgo\]. It is neither type-checked nor judged further, so what it takes from C is no problem of the load. A file that imports C and that no declared configuration builds by its constraints is refused as unbuilt alone (#acref("gdvwrz8xx5")).]

#ac("f86m9mc7f7")[A file of a package's directory named \*.s, \*.S or \*.sx, whatever the configurations' constraints say of it (asm\_amd64.s under Build("linux\/arm64") included), is refused at its first line and column: file:1:1: assembly, whose code no rule reads \[Assembly\]. One whose name starts with \_ or ., which go build ignores, is not refused, nor one in a directory that holds no .go file.]

#ac("ftyvbftf39")[A file of a package's directory that go build hands to another tool other than assembly, by the extension go\/build reads its name by (.c, .cc, .cpp, .cxx, .m, .h, .hh, .hpp, .hxx, .f, .F, .for, .f90, .swig, .swigcxx, .syso), whatever the configurations' constraints say of it, is refused at its first line and column: file:1:1: a source go build hands to another tool, whose code no rule reads \[OtherSource\]. One whose name starts with \_ or . is not refused, nor a file of another extension (.txt, .json).]

#ac("ye2tt6sza1")[A \/\/go:linkname directive in a file the load reads, a test file included, a line comment that starts \/\/go:linkname followed by a space, a tab or its end, is refused at the directive: file:line:col: \/\/go:linkname ties a name to code its declaration does not show \[Linkname\]. A comment that only resembles one (\/\/ go:linkname, \/\/go:linknamed) is not refused.]

#ac("y3j1pdkqky")[An import of unsafe in a file the load reads, a test file included, named, renamed, blank or dot, is refused at the import's path: file:line:col: imports unsafe, which reaches memory past the types rules read \[Unsafe\]. The file is still type-checked, so its other problems are listed beside the refusal. The refusals of a file are left out where an OptOut of Unsafe names the file (#acref("b5kd4pyn9f")).]

#ac("b5kd4pyn9f")[OptOut(Unsafe, file, reason) leaves out the \[Unsafe\] refusals of the one file it names, by the import path of its directory's package joined with the file's name by a slash, as an opt-out of Ignored names a file (#acref("da137vcntw")), every import of unsafe in it, and an external test file named by its own name (x\/raw\/x\_test.go): the file is still type-checked and judged by every other default, so its other refusals stand. An import of unsafe in another file of the same package, and in another package, is still refused; with an opt-out of each file that imports unsafe, the Load returns no error. Under several configurations, an opt-out of a file that one configuration alone builds (p\_darwin.go under Build("linux\/amd64") and Build("darwin\/arm64")) leaves out its refusal.]

#ac("m51fhbm2qh")[An OptOut of Unsafe is stale (#acref("vc09783pzr")) where the file it names imports no unsafe: OptOut(Unsafe, "m\/a.go", "reason"): stale: Load refuses nothing of Unsafe in m\/a.go. One whose scope names no file of a directory the module's walk lists fails the Load, as one of Ignored does (#acref("zd0kk22kre")): a path where no file lies and the file's path relative to the module's root, its scope names no file of the module; a directory, its scope names a directory, not a file; and a file of testdata, its scope names a file of no directory the module's walk lists.]

#ac("qp1kcft03e")[A use, called or taken as a value, of (reflect.Value).Call, (reflect.Value).CallSlice, (reflect.Value).Method, (reflect.Value).MethodByName, (reflect.Type).Method or (reflect.Type).MethodByName in a file the load reads, a test file included, resolved by type, so that an import alias, a method expression (reflect.Value.Call) and a method a type of the module gains from an embedded reflect.Value do not hide it, is refused at the method's name: file:line:col: uses (reflect.Value).MethodByName, a call through reflect that no reference shows \[ReflectByName\]; v.MethodByName("Run").Call(nil) is refused at both. reflect.DeepEqual, reflect.TypeOf, (reflect.Value).Kind and a method of the module named Call or Method are not refused.]

#ac("x6ht18wjq4")[A use, called or taken as a value, of a method of an interface, or of a type parameter's constraint, whose name and signature are those of a method #acref("qp1kcft03e") names, so that a reflect.Value or reflect.Type can stand behind it, is refused at the method's name: file:line:col: uses (m.Caller).Call, which (reflect.Value).Call can stand behind, a call through reflect that no reference shows \[ReflectByName\]. An interface method of such a name with another signature (Method(int) int) is not refused.]

#ac("dcpzzyadjg")[The refusals of the defaults are problems of the LoadError beside the load errors, sorted with them by file, line and column; a refusal in a file several declared configurations read is listed once and names no configuration: under Build("linux\/amd64") and Build("darwin\/arm64"), an import of unsafe in a.go, which both read, is one problem without (in …), listed before a type error of x\_linux.go, which names linux\/amd64.]


== A rule checks the shape of tests <req-shape>

`Tests()` selects the tests, and Load refuses every test out of shape (#adr("0013")): its markers (`[AAAMarkers]`), its one Act (`[OneAct]`) and an Assert that can fail (`[Assertion]`), by fixed defaults with no opt-out; and every skip a test reaches (`[Skip]`), by a default that `OptOut(Skip, scope, reason)` takes off for one function, method or var (#adr("0011")). Each refusal is a problem of the `LoadError`, `file:line:col: detail [Rule]`. The markers are `// Arrange`, `// Act` and `// Assert` unless the Load selects `// given`, `// when` and `// then` with `Markers(GivenWhenThen)` (#adr("0021")); the criteria below name the default's.

#ac("mynyc82743")[Tests() selects the functions of test files that go test runs as tests or fuzz targets: TestXxx(\*testing.T) and FuzzXxx(\*testing.F); not TestMain, benchmarks, examples or helpers.]

#ac("mmskjg8vye")[Load refuses each test that passes no function literal to t.Run, f.Fuzz or a helper that runs it as a case and whose body lacks one of the markers \/\/ Arrange, \/\/ Act and \/\/ Assert, holds one twice, or holds them out of order, each a problem of its LoadError: a missing marker at the test's name (file:line:col: test Name: no \/\/ Act marker \[AAAMarkers\]), one held twice at its second (\/\/ Arrange more than once), and two out of order at the earlier phase's marker (\/\/ Arrange after \/\/ Act).]

#ac("kh4hcp2yak")[Load refuses, in each test that passes a function literal to t.Run on a \*testing.T, to f.Fuzz on a \*testing.F or to a helper that runs it as a case, every marker, \/\/ Arrange included, that lies outside all such literals, at the marker: test Name: \/\/ Arrange outside the t.Run literal \[AAAMarkers\].]

#ac("v1gg7srf1j")[In a test whose markers all lie inside the function literals it passes to t.Run or f.Fuzz, Load judges each outermost such literal as a body of its own and refuses each one that lacks one of the three markers, at the literal (no \/\/ Arrange marker in the t.Run literal \[AAAMarkers\]), holds one twice, or holds them out of order: two subtests in sequence carry three markers each, and a literal passed inside another belongs to the outer one.]

#ac("hq2z2ek5xy")[Tests() leaves out a test function declared without a body, which a load holds only where a \/\/go:wasmimport directive imports it, assembly and \/\/go:linkname being refused (#acref("f86m9mc7f7"), #acref("ye2tt6sza1")): there is no body to judge.]

#ac("mv8m9mh0vb")[Load judges, for the test shape, a function literal that a test passes to a function or method of its own package as a case literal, as they judge one passed to t.Run or f.Fuzz, when that helper runs it as a case on the case's own testing value: outside the function literals and go statements of its body, the helper passes the parameter itself to t.Run or f.Fuzz, passes them a function literal one of whose own statements calls the parameter with that literal's testing parameters and no other testing value (t.Run(name, func(t \*testing.T) { t.Parallel(); body(t) })), or hands the parameter to another such helper; and it writes neither the parameter nor, in that literal, a testing value. A helper that only names the parameter (t.Run(name, func(\*testing.T) { \_ = body })), calls it on a testing value of its own (body(new(testing.T))), calls it inside a block or a literal of the case literal, or hands it on in a literal it never runs, runs no case: the literal it is given is judged as a nested block of the test's body, whose \/\/ Act marker is refused as lying in a nested block \[OneAct\] and whose Assert fails nothing \[Assertion\]. A refusal names the literal by the helper (in the run literal). A literal handed to a helper that only calls it is no case, nor is one handed to a function without a body. A helper is asked about each of its parameters on its own: one that hands a helper a parameter that is no case does not hide the parameter it hands to that helper's case (pick(t, body, nil) beside pick(t, nil, body)).]

#ac("ba5n9nhq4p")[Tests() tells whether the name after Test or Fuzz starts with a lower-case letter by its first character, not its first byte, as go test does: Testé is not selected, TestÉtat is.]

#ac("dkb01nf83h")[Load refuses, as \[Skip\], each call of Skip, Skipf or SkipNow of package testing that a test Tests() selects makes in its body, its case literals included, or in a function or method of its module that it calls, directly or through others, in every package of the module and under every declared configuration: at the call, once for every test that reaches it, test Name skips \[Skip\], and for a skip outside the test, naming the function it is in by its package's import path and its name, test Name skips in path.name \[Skip\], a method's as path.Type.name. A skip in the test's own body names no function, in an external test package as in any other.]

#ac("t1bfv32vfb")[OptOut(Skip, name, reason) leaves out the \[Skip\] refusals of the skips in the one function, method or package-level var name names, path.name or path.Type.name, a test's own body included (skip.Test\_aaaaaaaa\_Direct): every other skip is refused as before.]

#ac("fw4fnqh0qt")[Load refuses, as \[OneAct\], each body whose markers it judges, a test's own or that of a case literal, whose \/\/ Act or \/\/ Assert marker does not lie in the body's own block but in a block nested in it (an Act inside a loop, a branch or a block of the Arrange); whose Act phase, the statements of the body that start after its \/\/ Act marker and before its \/\/ Assert marker, is not exactly one statement; whose one statement is no assignment, var declaration or call (a loop, a branch, a block, a go or defer statement, a const or type declaration); or whose one statement calls a function literal anywhere in it: as its call, as an argument, as a value it assigns or declares (var got = func() int { ... }()), or in an expression it assigns to (got\[func() int { return F() }()\] = 1). A call whose callee holds a function literal anywhere in it calls that literal, whatever leads from the literal to the callee: a conversion (thunk(func() int { ... })()), a call that returns it (id(func() int { ... })()), a method of the converted value (thunk(func() int { ... }).run()), an index or a parenthesis; no such form is followed one by one. A literal passed uncalled to a call (apply(func(n int) int { ... }, 1)) is no call of it. A body whose markers it refuses as \[AAAMarkers\] it does not judge as \[OneAct\]: the marker refusal alone is reported for it.]

#ac("b6tzvnz53r")[Load refuses, as \[Assertion\], each body whose markers it judges, a test's own or that of a case literal, whose Assert phase, the statements that start after its \/\/ Assert marker in the innermost block, or case clause of a switch or select, that holds the marker, holds no statement that can fail the test: none runs a call of Error, Errorf, Fatal, Fatalf, Fail or FailNow of package testing, or a call that is passed a \*testing.T, \*testing.B, \*testing.F or testing.TB. A statement runs the calls it holds outside function literals and go statements, and those in the body of a function literal only where it runs that literal: one called where it stands (func() { ... }(), deferred too), passed to t.Run on a \*testing.T or f.Fuzz on a \*testing.F, or passed to a helper of the test's package that runs it as a case (#acref("mv8m9mh0vb")). A literal that is discarded (\_ = func() { t.Error("x") }), bound to a name (check := func() { ... }, even where check() is called), or passed to any other call, and the call a go statement starts, which may run after the test has ended, do not count. A body whose markers it refuses as \[AAAMarkers\] it does not judge as \[Assertion\]: the marker refusal alone is reported for it.]

#ac("v0dm6kp2ef")[Load refuses, at the return, as \[Assertion\], each return statement that can end a test before its Assert: in a body whose markers it judges, a test's own or that of a case literal, one that starts before its \/\/ Assert marker (in the Arrange, in the Act, or before the \/\/ Arrange marker of a case literal); in a test with case literals, one anywhere in the test's own body outside them, as a test returns nothing, so such a return ends the test before a case runs or does nothing. A return inside a function literal of the body, which ends that literal alone, and one after the \/\/ Assert marker, the Assert's own, are not refused; nor are the returns of a body whose markers it refuses, which has no Assert marker to judge them by.]

#ac("jtdvxr9s69")[Load, for \[Skip\], takes a function used as a value for a call of it: a method value of Skip, Skipf or SkipNow of package testing that a test or a function it reaches takes (skip := t.Skip, f := t.SkipNow, a value passed to a call) is refused where it is taken, as a skip, and a function or method of the module used as a value (need := requireTool; need(t)) is followed as a call of it. A package-level var of the module that a test or a function it reaches uses is followed into the value it is declared with (var RequireTool = requireTool in an export\_test.go file, used by the external test as p.RequireTool(t)), and a skip in that value outside any function is named by the var, path.name; a value assigned to the var after its declaration is not followed.]

#ac("gtvja9b3zs")[Load follows a test, for \[Skip\], into the functions and methods of every package of its module that the Load holds: the module's packages, and those it reaches only through an import, in a directory its walk skips. A skip in a helper of another package (internal\/testenv.Need calling tb.Skip, reached directly or through a helper of a third package) is refused at that skip, naming the test and the helper as path.name, and OptOut(Skip, "path.name", reason) leaves it out by that name.]

#ac("ckzafqmjpx")[Load also refuses, as \[Skip\], each call or method value of a method named Skip, Skipf or SkipNow of an interface, whatever the interface: an anonymous one (var s interface{ SkipNow() } = t), one the module names, or a type parameter's constraint; and it follows a call of an interface's method, other than package testing's, into every method of that name that a package of the module declares, so that a skip behind an interface is refused in the method that makes it. A call of another method of an interface that no method of the module of that name skips in is not refused.]

#ac("h91a5bv5ny")[Load also refuses, as \[Skip\], once, each use of Skip, Skipf or SkipNow of package testing or of any interface, called, taken as a method value or written as a method expression, anywhere in the code the tests' binaries hold (every file of their packages, test files included, and the non-test files of the module's packages those import, directly or not) that no test is followed to as #acref("dkb01nf83h"), #acref("jtdvxr9s69"), #acref("gtvja9b3zs") and #acref("ckzafqmjpx") follow it, naming the declaration it lies in: a skip in path.name that no test is followed into: a call that is not followed, such as one the standard library makes through an interface, can reach it \[Skip\], a method's as path.Type.name. A skip is refused wherever it is written rather than traced through every call that can reach it, such as the standard library's call of a String method through an interface (fmt.Sprint(named{t})), a plain function of the name of an interface's method, or a method of the name of testing.TB's. A skip that a test is followed to is refused for that test alone, in the receiver of a selector (need(t).Close()) and in the one call that declares several vars (var first, second = pair()) too. OptOut(Skip, scope, reason) leaves out a skip no test is followed to by the name of the declaration it lies in.]

#ac("cyt1yzhk53")[Load refuses, at the goto, as \[Assertion\], each goto statement in a test's body or in a function literal in it: a goto can jump past the Act or the Assert. A test without one is not refused for it.]

#ac("a6h1m678e2")[Load refuses, as \[Assertion\], each recover that can end a test before its Assert, refused where it stands rather than traced to the defer that reaches it: at the defer, each defer statement in a test's body or in a function literal in it that defers recover itself or a function literal, parenthesised or not, whose body calls recover outside the literals in it; and at the recover, naming the declaration it lies in (path.name, a method's as path.Type.name), each call of the builtin recover anywhere else in the code the binaries of the module's tests hold (every file of their packages, test files included, and the non-test files of the module's packages those import, directly or not) but one that a defer makes itself and one in the body of a function literal deferred where it stands, outside the literals in that body. A deferred recover turns a panic in the Arrange or the Act into a test that ends without its Assert, and passes; and a function, method or literal that calls recover in any other way can reach a test's defer by a name, a var, a field, an interface or a returned value. A helper that recovers a panic of the function it is given, in a literal it defers where it stands, is not refused: it ends the helper, not the test; nor is a call of a local function named recover.]

#ac("gnsdf30mpw")[Load, judging the Assert, counts a call as able to fail the test only through the test's own testing value: the \*testing.T, \*testing.B, \*testing.F or testing.TB parameter of the test or of a function literal it runs as a case (t.Run, f.Fuzz, or a helper of its package that runs it), by that parameter's name, a name the test binds to it or to a conversion of it to a testing type (var tb testing.TB = t, tb := testing.TB(t)), or such a conversion itself. A failing method of package testing called on it (t.Errorf, testing.TB(t).Errorf) or given it as a method expression's receiver ((\*testing.T).Errorf(t, ...)), and a call handed it, can fail the test; a conversion is no call. A failing method called on, or a call handed, any other value, a testing.TB that wraps the test's and drops its failures among them, cannot fail the test, and an Assert phase with no other statement that can is refused as holding none \[Assertion\]. A write of a testing value is #acref("h1khxa1jfj")'s to report.]

#ac("h1khxa1jfj")[Load refuses, as \[Assertion\], each write, in a test's body or in a function literal in it, of a variable of type \*testing.T, \*testing.B, \*testing.F or testing.TB, the test's own or any other, refused where it stands rather than traced to the value the variable then holds: at the variable, an assignment to it (t = &testing.T{}; tb, ok = new(testing.T), false; kept = t), a short declaration that redeclares it (t, ok := new(testing.T), false) and a range clause that assigns it (for \_, t = range ...); and at the &, its address taken (p := &t), through which anything can write it. After a write, a failing call through the variable may go to a testing value whose failures fail no test. A declaration that binds a new name (tb := t, var tb testing.TB = t) and a parameter that shadows the test's (t.Run(name, func(t \*testing.T) { ... })) write nothing and are not refused.]

#ac("rdxb5zbkg5")[Load holds every test that Tests() selects to the test shape, in every package of the module and under every declared build configuration, a test in a file one configuration builds alone (x\_linux\_test.go) included: one test out of shape, in any package, fails every Load of the module, also where the tests' rules judge only other packages, and a refusal in a file two configurations build is listed once, naming none of them. The test shape has no opt-out: no option names it.]

#ac("nd694tcnkc")[Under Markers(GivenWhenThen), Load holds each test to the markers \/\/ given, \/\/ when and \/\/ then, lower-case, as it holds it by default to \/\/ Arrange, \/\/ Act and \/\/ Assert (#acref("mmskjg8vye"), #acref("kh4hcp2yak"), #acref("v1gg7srf1j")): each once and in order, in its body or in each outermost case literal, and none outside them, each refusal \[AAAMarkers\] naming the convention's markers: test Name: no \/\/ when marker \[AAAMarkers\], \/\/ given more than once, \/\/ given after \/\/ when, \/\/ given outside the t.Run literal, no \/\/ given marker in the t.Run literal. A module whose tests carry these markers in shape, a note after a marker (\/\/ given: a store) included, loads under it.]

#ac("dp0pbg8wjp")[Under Markers(GivenWhenThen), Load judges the when phase as the Act (#acref("fw4fnqh0qt")) and the then phase as the Assert (#acref("b6tzvnz53r"), #acref("v0dm6kp2ef"), #acref("cyt1yzhk53"), #acref("a6h1m678e2")), each refusal keeping its rule and naming the convention's phases: test Name: the when phase holds 2 statements, want one \[OneAct\]; the when is no assignment, var declaration or call; the when calls a function literal; the \/\/ when marker lies in a nested block, not in the body beside \/\/ then; the then phase holds no statement that can fail the test \[Assertion\]; a return before the \/\/ then marker can end the test before its then; a return in the test's body, outside its case literals, can end the test before their then phases; a goto can jump past the when or the then; a deferred recover can end the test before its then.]

#ac("ws7m6p4w47")[Under Markers(GivenWhenThen), Load refuses each \/\/ Arrange, \/\/ Act or \/\/ Assert marker in a test's body, its case literals included, at the marker: test Name: \/\/ Arrange is a marker of ArrangeActAssert, and the Load selects GivenWhenThen \[AAAMarkers\]; and it judges no when or then phase of that test, as for a body whose markers are out of shape. A test that carries those markers alone is refused for each of them and for its missing \/\/ given, \/\/ when and \/\/ then markers; one that carries both conventions' markers is refused for the foreign ones alone. A comment that only starts with such a word (\/\/ Action, \/\/ Asserting) is no marker.]

#ac("sf7dwebzzf")[Markers(ArrangeActAssert) is the default: a Load with it refuses what a Load without Markers refuses, with the same texts. Under it, \/\/ given, \/\/ when and \/\/ then are no markers, neither read nor refused: a module whose tests carry them in shape is refused, with and without Markers(ArrangeActAssert), for the missing \/\/ Arrange, \/\/ Act and \/\/ Assert markers of each test alone, and a test in shape whose body holds a comment \/\/ then, in turn: beside its markers loads.]

#ac("e4svf1bmqr")[Loads of one module under Markers(GivenWhenThen) and without Markers, in one process and at once, each report the refusals of their own convention alone, the module being judged once under both and each Load keeping its own convention's (#adr("0004")): a module whose tests are in shape under one convention loads under it, whichever Load ran first, and fails the Loads under the other.]


== Load refuses what good practice rules out, unless a Load opts out <req-practice>

Defaults of every Load that a Load takes off for one scope with `OptOut(rule, scope, reason)`, naming a `Default` (#adr("0011")): imports of `plugin` and of the template packages, `fallthrough`, naked returns and `goto` outside tests, here; skips, package-level vars and `func init` in the sections of their own. Each refusal is a problem of the `LoadError`, `file:line:col: detail [Rule]`, the rule the name of its `Default`, the detail naming the scope an opt-out of it names: the rule's own unit, a package by its import path for an import rule, a function, method or var by name for the others. An opt-out never excuses a fixed default, which has no `Default` constant; `unsafe`'s opt-out is in #link(<req-circumvent>)[the section of its own].

#ac("cyszfsjvbv")[Load refuses each import of plugin in a file of a package of the module, test files included, at its path: file:line:col: package path imports plugin, which loads code no rule reads \[Plugin\]. OptOut(Plugin, path, reason) leaves out the refusals of the one package that path names by its import path, its external test files' included; the same import in another package is still refused.]

#ac("en7p3s9hf5")[Load refuses each import of text\/template or html\/template in a file of a package of the module, test files included, at its path: package path imports text\/template, whose templates reach methods by name \[Templates\]. OptOut(Templates, path, reason) leaves out the refusals of the one package path names; another package's are still refused.]

#ac("czw1fbnysc")[Load refuses each fallthrough statement in a file of a package of the module, test files included, at the statement: a fallthrough in scope, which runs the next case without its condition \[Fallthrough\], scope the declaration it lies in, path.name for a function or a package-level var, path.Type.name for a method. OptOut(Fallthrough, scope, reason) leaves out those of the one declaration scope names; another function's are still refused.]

#ac("fysexy9dqj")[Load refuses each return statement without results whose innermost function, a declaration or a function literal, names its results, at the return: a naked return in scope, which hides what it returns \[NakedReturn\]. A return with results, and one without results in a function or literal that has none, a literal inside a function with named results included, is not refused. OptOut(NakedReturn, scope, reason) leaves out those of the one declaration scope names.]

#ac("xxw3mvtnx5")[Load refuses each goto statement outside a test, in non-test files and in the helpers of test files, at the statement: a goto in scope, which jumps where the code's structure does not lead \[Goto\]. A goto in a test's body, or in a function literal in it, is refused by the test shape alone (#acref("cyt1yzhk53"), \[Assertion\]), which no opt-out excuses. OptOut(Goto, scope, reason) leaves out those of the one declaration scope names.]

#ac("vc09783pzr")[An OptOut that leaves out no refusal of its rule in its scope fails the Load as stale, a problem for each, named by no position and so listed before the refusals: OptOut(Rule, "scope", "reason"): stale: Load refuses nothing of Rule in scope. So does one naming a var its package does not declare, a declaration of a package that holds none by that name, and a scope where its rule refuses nothing. A module that does not type-check under a configuration is judged by no default, and no opt-out of it is stale: its load errors are reported alone.]

#ac("t2vt1ha0gm")[An OptOut whose scope names no package that the module's walk lists, by any import path the scope can be read to name its package by, or that path without a \_test suffix, fails the Load: OptOut(Rule, "scope", "reason"): its scope names no package of the module. So does a declaration given to an import rule (OptOut(Plugin, "m\/p.init", ...)), a scope in another module and one in a package the module does not hold. An external test package's path, its directory's with \_test, names a package of the module (OptOut(Init, "m\/p\_test.init", ...)).]

#ac("p6vyezkwg5")[With several declared build configurations, an OptOut is stale only when the refusals of no configuration hold its rule in its scope: an opt-out of a var that x\_linux.go alone declares, and one of the skip of a helper that a test of x\_linux\_test.go alone reaches, load for linux\/amd64 and darwin\/arm64.]


== A rule forbids package-level variables <req-vars>

No package-level var but sentinel errors, compiled regexps and `//go:embed` targets, and none in test files: package-level state is shared by every test of a binary and makes tests depend on each other's order. It is a default of every Load, which `OptOut(PackageVar, path.name, reason)` takes off for one var (#adr("0011")).

#ac("cz5v5ygcnr")[Load refuses, as \[PackageVar\], each package-level var of a non-test file of the module's packages that is not a sentinel error made by errors.New or fmt.Errorf, a regexp made by regexp.MustCompile, or a \/\/go:embed target, the var a \/\/go:embed directive precedes with nothing but blank lines and comments between them, as go build allows, and not a var that another declaration separates from the directive: at its name, declares var path.name, a package-level var other than a sentinel error, a compiled regexp or an embed target \[PackageVar\]. A regexp of regexp.MustCompilePOSIX is none of them; the blank identifier is never refused.]

#ac("fkq98ffv45")[Load refuses, as \[PackageVar\], every package-level var of a test file, in-package or external, but the blank identifier, sentinel errors and compiled regexps included: declares var path.name, a package-level var of a test file \[PackageVar\], an external test package's var named by its path with \_test.]

#ac("agzd3mk4yb")[Load exempts no package-level var by its name or its package's path: on a module with ssca's path it refuses the var stdlibs of package d9s.ch\/golang-stack\/ssca\/internal\/load like any other var, beside another var of that package, a var of its test file and a var stdlibs of another package.]

#ac("zptggx1c0c")[OptOut(PackageVar, name, reason) leaves out the refusal of the one package-level var name names, its package's import path and its own name joined by a dot (d9s.ch\/golang-stack\/ssca\/internal\/load.stdlibs): another var of the same package, a test file's included, and a var of the same name in another package are still refused.]


== A rule forbids init functions <req-init>

No `func init`: wiring happens where a program starts, in its `main`. An init runs in the test binary as well, so test files are judged too. It is a default of every Load, which `OptOut(Init, path.init, reason)` takes off for one package (#adr("0011")).

#ac("fvpazeye80")[Load refuses, as \[Init\], each func init declared at the top level of a file of the module's packages, non-test, in-package test and external test files alike, at its name: declares func path.init, which runs before every test and main \[Init\], path the package's import path, an external test package's with \_test. A method named init is not refused.]

#ac("yyggcyyt90")[OptOut(Init, path.init, reason) leaves out the \[Init\] refusals of the init functions of the one package path names, its non-test and in-package test files'; those of its external test package, path\_test.init, are still refused.]


== Load demands a doc comment on every exported name, unless a Load opts out <req-docs>

Every exported name of a non-test file, as revive's `exported` rule reaches it, has a doc comment that starts with its name. A name without one is refused, a problem of the `LoadError`, `file:line:col: kind path.Name: what its doc comment lacks [DocComment]`, the detail naming the scope an opt-out of it names; `OptOut(DocComment, scope, reason)` takes it off for one declaration by name (#adr("0011")). The doc comment is read by its first word, directives aside.

#ac("txm923tgmx")[Load refuses, in the non-test files of every package of the module but a package main, each exported function, and each method whose name and receiver type are exported, the type as written or as the type an alias of it names, without a doc comment, a comment of directives alone being none, or whose doc comment's first word is not its name, at its name: file:line:col: function path.Name: no doc comment \[DocComment\]; method path.Type.Name: doc comment does not start with Name \[DocComment\], the type the receiver's, an alias's resolved. A method revive's exported rule passes over by its name, such as String or Error, is refused like any other.]

#ac("esf3jkzx59")[Load refuses each exported type of a non-test file of a package other than main without a doc comment, or whose doc comment does not start with its name after an optional A, An or The, at its name: type path.Name: no doc comment \[DocComment\]; type path.Name: doc comment does not start with Name \[DocComment\]. An unexported type is not refused.]

#ac("b6f5zatxvv")[Load takes the doc comment of a parenthesised type group for each type of the group that has none of its own, directives aside, as go doc and revive's exported rule read it, and refuses the type when that comment does not start with its name; a type without a doc comment of its own in a group without one has none.]

#ac("w7hfbkjbks")[Load accepts a type's doc comment that starts with the type's name when that name is an article itself (type A, An or The), and still accepts an article before any other name.]

#ac("ma95rynmqp")[Load refuses each exported name of a const or var declaration of a non-test file of a package other than main without a doc comment that starts with it, at the name: const path.Name: no doc comment \[DocComment\]; var path.Name: doc comment does not start with Name \[DocComment\]. A spec's own doc comment is judged; a spec without one, directives aside, has its declaration's, judged when the declaration is not parenthesised and, in a parenthesised group, standing for each spec without one whatever it starts with; a spec with neither has none. Each name of a spec is judged alone, so that a doc comment starting with the first of two names refuses the second.]

#ac("gp8fvfqfwb")[Load refuses no doc comment, present or missing, of a name outside the default's reach: an unexported name; a name of a test file, an external test package's included; a name of a package main; a method whose receiver type is unexported, as written and as the type an alias of it names; a struct field; an interface's method.]

#ac("ny4x6hgm88")[OptOut(DocComment, scope, reason) leaves out the refusal of the one declaration scope names, path.Name for a function, type, const or var, path.Type.Name for a method: an opt-out of a type leaves its methods refused, and one of a method its type; every other undocumented name of the package is still refused. An opt-out of a documented name is stale and fails the Load (#acref("vc09783pzr")).]


== A rule selects the units it judges <req-select>

A rule starts on the `Code`, steps down from packages to files to functions, types or tests, keeps part of a selection with selectors and combines two selections of one kind (#adr("0009")); the selectors of types are those of ArchUnit (#adr("0015")).

#ac("sts3w9pf1a")[Packages().At(paths...) keeps exactly the packages whose import path is one of the paths: At("select\/core", "select\/web") keeps those two, not select\/web\/api below select\/web, nor select\/appcore, whose path only starts with the same letters.]

#ac("gefxskp2c1")[Packages().Inside(paths...) keeps each package whose import path is one of the paths or lies below one, element by element: Inside("select\/web") keeps select\/web and select\/web\/api; Inside("select\/app") keeps nothing of select\/appcore; Inside with the module's own path keeps every package of the module, whether or not its root holds one.]

#ac("p347z3je1j")[At and Inside fail the rule, AllowEmpty() or not, for each argument that matches no package of the selection they narrow, naming the argument, a package of the module that an earlier selector left out included; Inside(p) matches when p or a package below it is in the selection. Such a rule evaluates none of its conditions, its unmatched arguments are reported in place of an empty selection, and an argument is reported as unmatched through every later step down and set operation.]

#ac("js99yh7spe")[At and Inside match only the loaded packages, the module's own: a path of the standard library (fmt) or std matches none and fails the rule as unmatched.]

#ac("j5jmjn7bnt")[At and Inside take paths, not patterns: an argument ending in \/... is an invalid argument naming Inside as the form to use; no argument, and a path that is no import path as an import path pattern's path is not (".\/trace", "os ", "a\/\/b"), are invalid arguments too.]

#ac("a19bzsrm8p")[A step down holds every unit inside the selection: Files() on Packages every file of the selected packages, their in-package and external test files included; Funcs() on Files every function and method the selected files declare, Types() every package-level type, and Tests() every test function and fuzz target; and a skipped step changes nothing: Funcs(), Types() and Tests() on Packages hold what Files() followed by the same step holds.]

#ac("jd0sg179b4")[Funcs() on the Code starts from every function and method, and Types() from every package-level type, of every loaded file, test files included: a TestXxx is a function of its test file as well as a test.]

#ac("xhjz3hydpy")[Test() keeps the \_test.go files, on Files, and the functions, methods and types they declare, on Funcs and Types; NonTest() keeps the others.]

#ac("y1z5j5g47n")[Exported() keeps the exported functions and types, and Unexported() the others; a method counts as exported when its name is exported and its receiver's type is, as written or as the type an alias names: type alias = T; func (alias) Close() is a method of the exported T, as func (Alias) Close() is for type Alias = t.]

#ac("nycwymx31r")[Every selection has NameStartsWith, NameEndsWith and NameContains, which keep the units whose name starts with, ends with or contains one of the strings, and NameMatches, which keeps those whose name one of the regular expressions matches. A name is the identifier: a package's name, not its path; a file's base name with its extension; a function's or method's own name, not Type.Method; a type's or a test's name.]

#ac("z75cyt7694")[A name selector fails nothing of its own: a string that matches no unit keeps none, and the empty selection that leaves fails the rule unless AllowEmpty(). A name selector given no string or an empty one, and NameMatches given a malformed regular expression, are invalid arguments naming it.]

#ac("fdy67rb8e8")[a.Or(b) holds the units of either of two selections of one kind, a.And(b) those of both, and a.Except(b) those of a that b does not hold; a unit in both operands of Or is held, judged and reported once, and an empty operand changes nothing in Or and empties And.]

#ac("q701ptmk9h")[Types().Implementing(iface) keeps the types that implement the interface, by value or through their pointer, a method with a pointer receiver counting (Writer), a type that implements it by a promoted method (Wrapper, Outer) and an interface type whose method set holds the interface's (Source, which embeds io.Reader) included; NotImplementing(iface) keeps the others, so that the two partition Types. The interface is named by its package's path and its name (io.Reader), or by its name alone when it is predeclared (error), the package resolved whether the loaded code imports it or not.]

#ac("c309w5gn9s")[Types().Embedding(type) keeps the struct types with an embedded field of the type or of a pointer to it (Writer with sync.Mutex, Locked with \*sync.Mutex) and the interface types that embed it (Source with io.Reader), a field of their own: a named field (Named's mu) and a field promoted from another embedded type (Outer's, through Writer) do not count; NotEmbedding(type) keeps the others. The type is named as Implementing names an interface, of any kind, a type of the module included (kinds\/shapes.Writer).]

#ac("sqyd3vst31")[Types().Interfaces() keeps the interface types, a constraint included (Number), and NonInterfaces() the others.]


== A rule that cannot prove anything fails <req-proves>

A rule that matches nothing, states nothing or is given what it cannot judge proves nothing, and a rule that proves nothing must fail rather than pass.

#ac("ct1egmv470")[A rule whose selection is empty fails the test, unless the selection says AllowEmpty().]

#ac("q2fkcc1wag")[A rule with no condition after Must() fails the test.]

#ac("qy5w8w02t6")[A rule given an invalid argument (a malformed regexp, import path pattern or package path, an empty list) fails the test naming the argument, and evaluates none of its conditions.]

#ac("eqzq8h64rg")[An import path pattern is malformed, an invalid argument, unless it is std or an import path, optionally followed by \/..., whose elements are none of them empty, . or .., and hold only letters, digits and the characters -.\_\~+: "os ", ".\/os", "o s", "a\/\/b" and "os\/.\/x" are malformed, as the path of an OptOut's scope is.]

#ac("cwv0ns17s3")[A rule that proves nothing reports only its first reason, in this order: its invalid arguments; else a missing condition; else the arguments of At and Inside that matched nothing; else an empty selection.]

#ac("z9fjcqkw7k")[A set operation on selections of two loads (Load(Module(a)) and Load(Module(b))) is an invalid argument naming both operands; selections of two Loads of one module that share its cached load are of one load and combine.]

#ac("v3r4dcvext")[AllowEmpty() counts only on the selection Must() ends: written before a step down (Packages().AllowEmpty().Files()) or on an operand of a set operation, it is an invalid argument.]

#ac("k62sfzn0zd")[The steps that #adr("0015") adds check their arguments, each invalid one failing the rule as an invalid argument naming it: Implementing, NotImplementing, Implement and NotImplement given an empty name, a name no package declares as a type (io.Nope, kinds\/gone.I, a bare name that is no predeclared type) or one of a type that is no interface (os.File, sync.Mutex); Embedding and NotEmbedding given an empty name or a name no package declares as a type (sync.Nope, Nope); BeInside given no path, a malformed one (.\/kinds) or a pattern ending in \/..., naming the path it reads as Inside does; and NotCall on functions and NotReference given no name.]

#ac("yjkya2gxkd")[The argument of NotBeImportedBy and OnlyBeImportedBy is a selection of the rule's load that holds a package: a selection of another load is an invalid argument naming both selections, and one that holds no package is one too, since a rule over no importer proves nothing; AllowEmpty() written on it is an invalid argument, as on an operand of a set operation; its own invalid arguments are the rule's, and an argument of its At or Inside that matches nothing fails the rule as unmatched, in place of its holding no package.]

#ac("gz56vjn2x2")[Code.Areas checks its areas, each invalid one failing the rule as an invalid argument naming it, its references unjudged: no area; the zero Area; an area whose packages are a selection of another load; one without a name; two of one name; one whose packages say AllowEmpty or hold none; and an invalid argument of its selection, carried with the area's name; an argument of its At or Inside that matches nothing fails the rule as an unmatched argument of the rule's own does.]

#ac("xe8bww3c1g")[Areas nest as a tree read from their packages, an area whose packages another holds nested in it: two areas of the same packages, and two that share a package while neither holds every package of the other, are invalid arguments naming both and, for an overlap, the packages they share; so is a surface of an area that holds a declaration of an area nested in it which no surface of that nested area holds, since a reference entering both needs a surface of each.]

#ac("kt7tx2wdtg")[Surface and the grants check their arguments, each invalid one an invalid argument naming the surface and its area: the zero AreaSurface, named by its place among the area's surfaces; no name; a name twice in one area; no selection; a nil Selection; a selection of another load; one that holds nothing or says AllowEmpty; one holding a declaration outside the area, each named; neither For nor Public, both, Public twice, For with no name, and For naming a name that no area given to the rule has, the name named; SurfaceNames with no name, or a name that is not a package's path and a name, lies outside the area, is a function or a type, or that no package of the area declares; an unmatched argument of a selection's At or Inside fails the rule as one of the rule's own does.]

#ac("nbjartby1s")[ImplementedBy checks its arguments, each invalid one an invalid argument naming the surface and its area: a name that no area given to the rule has, the name named (htpp), and a surface that holds a declaration that is neither an interface type nor a method an interface declares, the first such declaration named (shop's repo package, holding the struct Record).]

#ac("jbf45m34q5")[AllowCycle checks its arguments, each invalid one an invalid argument naming the opt-out: the zero Area, an area that is no area of the rule, one area twice, an empty or blank reason, two areas that are no siblings, and a pair allowed twice, in either order.]


== A rule bounds what code imports and who imports it <req-imports>

Conditions on what the selected code imports, and on which packages may import the selected ones (#adr("0015")).

#ac("wg4dqpvxkm")[NotImport(patterns...) reports each import that matches a forbidden pattern, in the selected packages' non-test files or in the selected files.]

#ac("fv77wexkjk")[OnlyImport(patterns...) reports each import that matches no allowed pattern, where the pattern std stands for every package of the standard library, in the selected packages' non-test files or in the selected files.]

#ac("xp00fex5pz")[Packages().Must().NotBeImportedBy(importers) reports each import of a selected package by a non-test file of a package that the selection importers holds, at the import, as NotImport reports one: NotBeImportedBy(Packages().Inside("importedby\/http")) reports http's import of domain; an in-package test file of http that imports domain, and an external test package of domain, are no importers.]

#ac("jvtfph17h6")[Packages().Must().OnlyBeImportedBy(importers) reports each import of a selected package by a non-test file of a package of the load that importers does not hold, a package of the selection included (domain\/rules importing domain under Inside("importedby\/domain")), at the import; test files are no importers, as for NotBeImportedBy. An import from another module, which the load does not hold, is not seen.]


== A rule forbids calls to given functions and uses of given declarations <req-calls>

Conditions on what the selected code calls and uses, resolved by type (#adr("0015")).

#ac("ft90z165w9")[NotCall(names...) reports each use, called or taken as a value, of a listed builtin, function or method, resolved by type, so that an import alias does not hide it and a local of the same name is not reported, in the selected packages' non-test files or in the selected files.]

#ac("rqw24k1j72")[Files().Test().Must().NotCall(names...) judges the in-package and external test files: it reports each use of a listed function in a test's body, in a function literal the test passes to t.Run, and in a helper of the test file, so that time.Sleep, os.Setenv, os.TempDir and reflect.DeepEqual can be forbidden in tests; a use in a non-test file is not reported.]

#ac("g5zbxd0sak")[NotCall(names...) given a name that no use can ever match fails the rule as an invalid argument naming it and why: a bare name that is no builtin; a package path that is neither of the standard library nor of the module (rand for math\/rand), or a package of the module that does not exist; a function, type or method its package does not declare; or a function or method written otherwise than NotCall names its uses, which the failure then quotes: the wrong receiver form ((strings.Builder).Reset for (\*strings.Builder).Reset), Type.Method without the parentheses, a generic receiver without its type parameters ((\*sync\/atomic.Pointer).Load for (\*sync\/atomic.Pointer\[T\]).Load). Names are resolved against the module's packages and the standard library, whether the loaded code imports them or not; the zero Code holds no package and accepts builtins alone.]

#ac("yv0sbww54n")[NotCall names a method of a generic type by its generic origin, as #acref("g5zbxd0sak") requires it to be written ((\*sync\/atomic.Pointer\[T\]).Load), and reports each use of that method on any instance of the type, called (p.Load() on an atomic.Pointer\[int\]) or taken as a value (p.Load on an atomic.Pointer\[string\]), naming the use by the origin.]

#ac("x1nps6gtwd")[Funcs().Must().NotCall(names...) reports each use of a listed function, named and resolved as #acref("ft90z165w9") and #acref("g5zbxd0sak") have it, in a selected function's declaration, its signature, body and function literals: Funcs().NonTest().NameStartsWith("Must").Must().NotCall("panic") reports MustParse's panics, the one in its function literal included, and not the panic of another function of the same file.]

#ac("qdxmaxeaa6")[NotReference(names...) reports each use, read or written, called or not, of a listed declaration: a builtin, function or method named as NotCall names it; a package-level var, const or type by its package's path and its name (os.Args, references\/lib.Limit, time.Duration); and a field of a struct type its package declares, by the type (references\/lib.Config.Port), used in a selector, as a composite literal's key, written, or promoted through an embedded type. Uses are resolved by type, so that a local of the same name (Args) and a field of the same name of another struct type are not reported; a use is reported where it stands, a qualified one at its qualifier. On Packages it judges the selected packages' non-test files, on Files the selected files, and on Funcs the selected functions' declarations, as #acref("x1nps6gtwd") reads them.]

#ac("qynytrar45")[NotReference(names...) given a name that no use can ever match fails the rule as an invalid argument naming it and why, its packages resolved as #acref("g5zbxd0sak") resolves NotCall's: a bare name that is no builtin (Args); a package that does not exist (references\/gone.X) or does not declare the member (os.Nope); a type without the field or method (references\/lib.Config.Nope); or a declaration written otherwise than NotReference names its uses, which the failure then quotes: a method written as Type.Method or with the wrong receiver ((\*strings.Builder).Reset for strings.Builder.Reset and for (strings.Builder).Reset), and a field promoted through an embedded type by the type that declares it (references\/lib.Config.Port for references\/lib.Outer.Port). NotReference() with no name is an invalid argument.]


== A rule bounds names <req-names>

A condition on the names of the selected units.

#ac("tzszz9tvr4")[MatchName(expr) reports each selected package, file, function, type or test whose name the regular expression does not match.]


== A rule bounds where functions and types lie and what types implement <req-placement>

ArchUnit's rules of where units of a kind live (types named `*Handler` in `.../http`) and of which types implement an interface, as conditions on functions and types (#adr("0015")).

#ac("dgfb4fa1xm")[Funcs().Must().BeInside(paths...) and Types().Must().BeInside(paths...) report each selected function, method or type whose package lies outside the paths, read as Inside reads them, element by element: BeInside("inside\/http") passes inside\/http and inside\/http\/admin, and reports inside\/store and inside\/httpx, whose path only starts with http's. A unit lies in the package of its file's directory, an external test file's included, and is reported at its name, naming that package.]

#ac("g3n9qpvfg2")[BeInside naming the module's own path holds every unit, whether or not the module's root holds a package; naming a path that matches no package of the module, one that only starts with a package's path included (inside\/htt), it fails the rule as an unmatched argument of Inside does, naming the path, and evaluates none of the rule's conditions.]

#ac("axas9y35yf")[Types().Must().Implement(iface) reports each selected type that does not implement the interface, read and named as Types().Implementing reads and names it, a generic type judged as instantiated with its own type parameters, and NotImplement(iface) each that does: Implement("implements\/domain.Repository") passes Store and the generic Box, which implement it through their pointers, and reports Cache; NotImplement reports web's Handler, which implements it by value. The interface's methods are compared with the type's in the types that the type's own package sees.]


== A rule pins the exported surface of a package <req-surface>

A rule over packages states the exact set of names a package exports, so that an unintended change to the surface fails a test and an intended one changes the spec first (#adr("0010")).

#ac("ta0apbnrv8")[Packages().Must().ExportExactly(names...) reports each exported const, var, func and type that a non-test file of a selected package declares at the top level and the list does not name, and each top-level name the list names that the package does not declare.]

#ac("mz9m3gbtr3")[ExportExactly(names...) reads a package's surface as its non-test files build it, as go doc shows it and a caller imports it, whatever methods its in-package test files declare on its types: a method an export\_test.go file declares is no member of its type, reaches no unexported type through its signature (func (t Thing) Peek() hidden leaves hidden and hidden.X unnamed), is promoted into no type that embeds its receiver (func (inner) Debug() names no Pub.Debug), and hides no member a type gains from one it embeds (func (Pub) Name() in a test file leaves Pub.Name, promoted from inner, named).]

#ac("whwkmcz2wp")[ExportExactly(names...) names a member of an exported type as Type.Member: an exported method declared on the type or its pointer, whatever the form of the receiver, a receiver written by an alias of the type included (type alias = T; func (alias) Close() exports T.Close), an exported field declared in its struct, an embedded field by its type's name, and an exported method listed in its interface. It reports each such member the list does not name and each listed member the package does not declare, and leaves out the members promoted from an exported embedded type, which are pinned where they are declared.]

#ac("sye6227b7j")[ExportExactly(names...) names as Type.Member each exported field and method that a type gains from an unexported type it embeds, directly or through further unexported embedded structs, whatever that type's kind: a struct's fields and methods, an interface's methods, and the methods of a type defined over any other type (type counter int with the method Inc; type S struct{ counter } exports S.Inc); and each exported method an interface gains from an unexported interface it embeds; it reports a struct's at the embedded field the member comes through and an interface's where the method is declared. A member that the type's own shadows, that two embedded types make ambiguous, or that comes through an exported embedded type is not named for the type.]

#ac("s2bjjr9gck")[ExportExactly(names...) names as type.Member, by the unexported type's name, the exported members of each unexported type the exported surface reaches: through the type of an exported const or var, the signature of an exported function, the constraint of a type parameter of an exported function or of an exported or a reached type, the terms of its union included (func Run\[T doer\](v T) reaches doer), or an exported member's type or signature of an exported or a reached type, type arguments included. The members of an unexported type nothing exported reaches are not named.]

#ac("xxj27pqzyw")[ExportExactly given no name, a name that is neither an exported identifier nor an identifier and an exported identifier joined by a dot, or a name listed twice fails the rule as an invalid argument; impl.Do is a valid name.]

#ac("t65bw5fef2")[ExportExactly(names...) names as Type.Member each exported method that a struct type gains from an unexported interface of its package it embeds, directly or through unexported embedded structs (type impl interface{ Do() }; type S struct{ impl } exports S.Do, and type U struct{ inner }, inner embedding impl, exports U.Do), reported at the embedded field the method comes through; a method the interface takes from an exported interface it embeds is pinned there and not named for the type.]

#ac("hejb56fz6s")[ExportExactly(names...) names as Var.Field each exported field of the unnamed struct type an exported var is declared with, directly or through a pointer (var Config struct{ Port int } exports Config.Port), and each member that struct gains from the unexported types it embeds, as #acref("sye6227b7j") names a type's, reporting each at the field. An unnamed struct type anywhere else, nested in such a field, in a signature, in an element type or in a field of a type, has its fields named by nothing; the named types inside it are reached all the same (#acref("s2bjjr9gck")).]

#ac("ab2rpr9xne")[ExportExactly(names...) names none of the fields and promoted members of a type defined over another named struct or interface type (type T2 T1) when that type is exported or of another package: they are pinned where that type is declared. Over an unexported type of its package, which the list may not name, the defined type names them as its own (type T3 inner exports T3.X and T3.Do): the exported fields its struct declares, the exported methods its interface declares, and the members it gains from unexported embedded types. The defined type's own methods are named as any type's (#acref("whwkmcz2wp")).]

#ac("c6pthv2zzt")[ExportExactly(names...) reads the surface of a package that several declared build configurations build as the union of what each exports: a name exported only by x\_linux.go is exported, and a listed name that no configuration exports is reported once, at the package.]


== A rule holds a module to its areas and their surfaces <req-areas>

Architecture is stated as areas, named selections of packages that nest as a tree, and their named surfaces, each granted to the areas that may use it: ports and adapters with nesting, checked by one rule (#adr("0016")). Go's export is per package, and an area spans packages that must export to each other, so exported is not offered: a reference that crosses into an area needs a surface of it open to the referrer.

#ac("er5mk1eas8")[Code.Areas(areas...).Check(t) reports each reference, in every file of every package of the module, test files included, that crosses into an area off every surface of it granted to the referrer, at the reference, naming the referrer's innermost area, the declaration, and the surfaces of the area that hold it with the areas they are granted to \[Areas\]: on shop's bad side, http's use of the repository port granted to persistence and cmd, persistence's use of the domain's rules, which no surface holds, and the domain's uses of persistence's store, granted to cmd; references within one area's packages, the domain's of its rules and its port among them, and those through a surface granted to the referrer, http's test file's included, pass, so that shop's good side passes.]

#ac("jskj69v9zf")[Areas and surfaces are values, each built in one expression: Code.Area(name, pkgs, surfaces...) builds an area with its surfaces, and Surface(name, selections...) a surface, whose For(names...), Public() and ImplementedBy(name) each return a new surface and leave the receiver as it was; grants name areas by name, resolved among the areas given to the rule. A surface given to two areas is a copy in each: in nested, the surface spans, holding trace's types and functions, given to core for app and to trace for core, lets app use trace's Start and Span.Name through core and has them refused by trace, whose copy is for core alone, naming trace's surface spans for core.]

#ac("x5tm5t8s87")[A reference is the use of an identifier, resolved by type, in a test file as in any other: a call or a value, a method value among them, a type, a selected field or method, a promoted one by the type that declares it, a type argument, a conversion, a type assertion and a composite literal's key; a blank import is a reference to its package, which a surface holds when a Packages selection of it holds the package. In refs, user is refused its uses of Secret as a type argument, a conversion and an assertion, of the promoted field meta.Name and method meta.Describe, its blank import of lib\/quiet, which no surface holds, and its test file's use of Hidden; its uses of Open, of Config with its own field Port as a literal's key and a selection, and its blank import of lib\/side, which the surface effects holds, pass. A field of an unnamed struct is reached through its struct and no reference of its own.]

#ac("xbgyt5h713")[A declaration may lie in several surfaces of its area, and a reference to it passes when any surface holding it is granted to the referrer: in refs, ops' use of Open is refused, naming api for user, while api alone holds it, and passes once maintenance, for ops, holds it too; its uses of Config and Config.Port, which api alone holds, are refused either way.]

#ac("mdjn5k9zfh")[A reference that enters several areas needs, at each, a surface of that area granted to the referrer, and a grant to an area covers the areas nested in it: in nested, app's uses of trace's Start and Span.Name are refused twice at one place, by core, whose surfaces hold neither, and by trace, whose surface spans is for core; engine, inside core and outside trace, is refused its use of trace's Internal, off spans, and passes with Start and Span; trace's use of core's Helper, off every surface of core, passes, being within core, and its use of config's Name passes through the surface names, granted to core.]

#ac("qz9za96mn4")[Public() grants a surface to every area of the rule, and so to every package of the module, each of which lies in one: nested's tool, an area of its own, is refused config's Name while the surface names is for core, and passes once names is public.]

#ac("q8jq7xcevj")[Every package of the module lies in an area of the rule: Check reports each package that lies in none as package \<path\> is in no area, at the package clause of its first file, a non-test one where it has one \[Areas\], and judges none of its references, since no grant can name it; an external test package is its package's, and the directories the load skips (testdata, those whose name starts with \_ or ., a nested module's) hold no package of the module. In shop's rest, with the area domain alone, shop\/report is reported once, its external test package with it, and its use of the domain's Hidden, which no surface holds, is not judged, while its testdata, \_draft and the nested module tools are not reported; with a catch-all area rest beside domain, holding every package outside it, report is in an area like any other, and its use of Hidden is refused. No name exists for the packages in no area.]

#ac("exw5w148z3")[SurfaceNames(names...) holds the named package-level vars and consts alone, each named by its package's path and its name (nested\/config.Name): with nested\/config.Name alone, tool's use of config's Secret is refused; with both names, it passes.]

#ac("yj6ks13fs9")[The rule judges the references of every build configuration the Load declares, each reported once: with linux\/amd64 and windows\/amd64 declared, builds' use of lib's Windows in user\_windows.go is refused and its use of Linux in user\_linux.go, which a public surface holds, passes.]

#ac("a74fx1gxrm")[A surface is closed: each declaration it holds reaches, through a function's or method's signature, its receiver and its type parameters' constraints included, the type of a var, const or field, and what a type is defined as, its constraints and the types its interface embeds, a type's fields and methods being declarations of their own, only types that lie outside the surface's area or that the surface, or a surface open to every user of it, holds; else the rule reports the declaration, naming the surface, its area, the declaration and the type it reaches \[Areas\]. In closed, the surface funcs is refused New, which returns the hidden impl, and Each, whose constraint no surface holds, and options is refused Options' field Limits, which maps to the type Limit no surface holds; Options' unexported field is no part of it, and Level, held by a public surface, closes its field Level; Run, which takes Options, passes while funcs is for user alone, as options is, and is refused once funcs is for admin too.]

#ac("z81epxc2tt")[Surface.ImplementedBy(area) requires each interface the surface holds to have at least one type of the area's non-test files that is no interface and implements it, by value or through its pointer, a method with a pointer receiver counting; an interface with none is reported at its declaration, naming the surface, its area and the implementing area \[ImplementedBy\]: shop's repository port, implemented by persistence's Store through its pointer, passes ImplementedBy(persistence) and is refused ImplementedBy(http).]

#ac("zfg4ppfzfk")[A surface whose package lies under an internal directory that one of its users cannot import by Go's rule is an invalid argument naming the package, the internal directory and the first such user: a user is a package of an area the surface is granted to, or, for a public surface, any package of the module outside its area; inner's port under inner\/x\/internal passes for x, the area holding inner\/x, and is refused for y and as public.]

#ac("agjd3e935t")[No cycle between sibling areas, the areas nested directly in one area or in none: a reference from inside one sibling into another that passes, through a surface granted to it, is an edge from the one to the other, and each set of siblings that reach each other by edges is reported once, without a position, naming its areas in the rule's order and each edge between them at the first reference that makes it \[Areas\]. In cycles, a and b, using each other, form one cycle; a, b and c one cycle of three; a reference refused, a's use of b's surface granted to b alone, makes no edge and no cycle; a nested area using its parent forms none.]

#ac("g5rhbtr35x")[Areas.AllowCycle(a, b, reason) leaves the references between the sibling areas a and b, both ways, out of the cycle check, so that a cycle they form passes, and one of three, a, b and c, through those references passes too; an opt-out whose pair lies on no cycle, the pair taken with every edge, fails the rule as stale, without a position \[Areas\].]


== #adr("0001") · One public package over a loading edge and a plain model <crit-adr-0001>

#ac("yszvae8e23")[No package of ssca but internal\/load imports os, io\/fs, os\/exec, go\/build or net\/....]

#ac("jabtfcew4q")[No Go file of ssca imports C.]


== #adr("0002") · Load type-checks from source with the standard library <crit-adr-0002>

#ac("x4n25dncgq")[Every file of ssca imports only the standard library and ssca's own packages.]

#ac("qf96vxk3hd")[No file of ssca imports os\/exec: loading runs no program.]


== #adr("0003") · The packages of required modules are opaque <crit-adr-0003>

#ac("scdsa70f02")[Load reads no file of a required module: a module that go.mod requires and replaces by a directory beside the module's, whose code does not type-check, leaves the load of the requiring module without an error.]

#ac("vyjfj4zyrc")[A type of the module that embeds a type of an opaque package, directly or through an embedded field of the module's own, loads: a selector on a value of it that names a member it does not declare (t.Method, u.Method) and its use as a value of an interface it satisfies only through the opaque type's methods (var \_ io.Reader = T{}) report nothing; assigning it to a type that is no interface (var \_ int = T{}) still fails the load at that position.]


== #adr("0004") · The standard library and the loaded modules are type-checked once per process <crit-adr-0004>

#ac("m4qa3rnaex")[A Load after the first on the same standard-library cache opens no file under GOROOT; the first opens some.]

#ac("k4fwp83sq5")[Loading a module that imports a standard-library package with test files opens files under GOROOT, none of them a \_test.go file.]

#ac("p7j2nfagme")[A module's import of a package that only GOROOT's vendor directory holds (golang.org\/x\/net\/dns\/dnsmessage) fails the load, from a fresh cache beside an import of the package that vendors it (net), and from a cache that a Load of that package made warm; so does an import of it by its directory below GOROOT\/src (vendor\/golang.org\/x\/net\/dns\/dnsmessage).]

#ac("j37qp3qn1p")[Every fixture module under ssca's testdata loads to the same packages, files, type information, standard-library imports and errors from a cache that earlier Loads, in a seeded random order, made warm as from a fresh cache.]

#ac("q4pfgxjp0r")[Loads of every fixture module that run at once on one fresh cache each get the result of a fresh cache, with no data race under go test -race.]

#ac("kdb7c3q77z")[Load takes the standard library from the one cache of the host's configuration in stdlibs: after a Load of a module that imports strings, that cache holds strings, checked.]

#ac("nevrw8tgk6")[A second Load of a module whose files are unchanged, on one standard-library cache, returns what the first loaded, the same file set and type information: it parses and type-checks nothing anew.]

#ac("yavjncm8d2")[Loads of one key that start at once on one fresh cache run one load of it, and each gets that load's result.]

#ac("snxjaxmmze")[A load that fails is kept under its key: a later Load of the same key gets the same problems without loading again.]

#ac("vrkaapff6k")[A Load after a file of the module was added, removed, or rewritten with another size or modification time loads the module afresh and sees the change.]

#ac("b416yfk33k")[Load() run in a directory of the module below its root takes the load that a Load naming the module's root made: the same file set and type information.]

#ac("w99nye80sy")[Load keeps the modules it loads beside the standard library of the host's configuration in stdlibs: after a Load of a module, that cache holds the module's load, done, under its root.]

#ac("xhzcvfm6ra")[Load keeps a module's load beside the standard library of each configuration it declares in stdlibs: after a Load of a module for linux\/amd64 and plan9\/386, the standard library of each keeps the module's load, done, under its root.]

#ac("dtjkk4mhs9")[A Load that declares the configurations of an earlier Load of an unchanged module in another order takes that Load's loads, parsing and type-checking nothing anew: for each configuration, the same file set and type information.]

#ac("eenq3af9j1")[Loads of one unchanged module with other opt-outs share its one cached load, judged once: after a Load with an opt-out, a Load without it fails with the refusal the opt-out left out, and a further Load with it takes the first's parsed files, so that a set operation on selections of the two keeps the functions both hold.]


== #adr("0005") · Check reports each violation by position, and Load returns one LoadError <crit-adr-0005>

#ac("bv4g9b3d43")[Each violation is its own Errorf, \`ssca: file:line:col: detail \[Condition\]\`, and the Errorfs of one Check come in order of file, line and column, whatever the order of the conditions.]

#ac("ea8b8pdg6q")[Positions name files relative to the directory the test runs in.]

#ac("af9e6k1kn3")[A load that finds several errors returns all of them, each once, as the Problems of one LoadError beside the zero Code; its text is ssca: , the call as written, : and the problems, one a line.]

#ac("hw4ch05ffk")[Check calls Helper in every function of ssca a failure passes through, so that the failure is reported at the caller of Check, not inside ssca.]

#ac("mpg8nak4v0")[A rule that proves nothing names its chain as written: the start, every step down, every selector with its arguments, every set operation with its operand's chain as written, AllowEmpty(), Must() and every condition with its arguments, in order.]

#ac("pd5rw14ph6")[A package is reported at the package clause of its first non-test file by file name, or of its first file when it has only test files.]

#ac("mvt5s05djg")[A \/\/line directive changes no position or name that ssca reports: a violation, a load error and a file's name, the one MatchName judges included, name the file as it is in its directory and the line and column in it.]

#ac("xkstdn9shy")[A Load in a directory other than the one the process first loaded the module from names the module's files relative to its own directory, in Check's reports and in the load's errors alike.]

#ac("nnq4ex6wqp")[A LoadError's problems, load errors and refusals together, come sorted by the file they name, then line and column, whatever the order they were found in: a type error of package m\/b, type-checked before the package m that imports it, follows a type error in m's a.go and the refusal of a\_plan9.go.]


== #adr("0006") · A rule is a chain of phase types: start, select, Must, Check <crit-adr-0006>

#ac("fr92f95vr0")[Selections and rules are values: deriving a rule, a narrower selection, a step down or a set operation from a selection leaves it, and each operand of the set operation, as it was.]

#ac("tx4mtz7yq3")[Each selection type offers Must and no Check, and each rule type Check and no Must; steps go down only: Packages offers Files, Funcs, Types and Tests, Files offers Funcs, Types and Tests, and Funcs, Types and Tests offer none of them, nor Packages.]

#ac("h2mfz0kyvb")[No selection, rule or Check writes into the Code it starts on: rules of every kind, checked at once by tests running in parallel on one loaded Code, each report what they report alone, with no data race under go test -race.]

#ac("bbf3vc2wkv")[Package d9s.ch\/golang-stack\/ssca exports exactly: Load, Option, Module, Build, OptOut and Markers; Default with String, and its constants Plugin, Templates, Skip, Fallthrough, NakedReturn, Goto, PackageVar, Init, DocComment, Ignored and Unsafe; Convention with String, and its constants ArrangeActAssert and GivenWhenThen; LoadError with Error and Problems; Code with Packages, Files, Funcs, Types, Tests, Area and Areas; Area; Surface; AreaSurface with For, Public and ImplementedBy; Selection; SurfaceNames; Areas with AllowCycle and Check; Packages with At, Inside, NameStartsWith, NameEndsWith, NameContains, NameMatches, Or, And, Except, Files, Funcs, Types, Tests, AllowEmpty and Must; PackageRule with NotImport, OnlyImport, NotBeImportedBy, OnlyBeImportedBy, NotCall, NotReference, MatchName, ExportExactly and Check; Files with Test, NonTest, NameStartsWith, NameEndsWith, NameContains, NameMatches, Or, And, Except, Funcs, Types, Tests, AllowEmpty and Must; FileRule with NotImport, OnlyImport, NotCall, NotReference, MatchName and Check; Funcs and Types, each with Test, NonTest, Exported, Unexported, NameStartsWith, NameEndsWith, NameContains, NameMatches, Or, And, Except, AllowEmpty and Must, Types also with Implementing, NotImplementing, Embedding, NotEmbedding, Interfaces and NonInterfaces; FuncRule with NotCall, NotReference, BeInside, MatchName and Check; TypeRule with Implement, NotImplement, BeInside, MatchName and Check; Tests with NameStartsWith, NameEndsWith, NameContains, NameMatches, Or, And, Except, AllowEmpty and Must; TestRule with MatchName and Check.]


== #adr("0007") · Load takes options and no test, and returns a LoadError <crit-adr-0007>

#ac("qr5p23cr0t")[Load takes no testing.TB: for a module that loads it returns the Code and a nil error; for one that does not, the zero Code, on which every selection is empty, and an error that errors.As matches as a LoadError, whose Problems are the problems found.]

#ac("swxmkxscd1")[Load fails, naming the options as written and reading nothing, on a nil Option, on Module with an empty directory, and on more than one Module option.]


== #adr("0008") · The test declares the build configurations it is judged under <crit-adr-0008>

#ac("hwk7r60vrd")[Load fails, naming the options as written and reading nothing, on a Build whose target the Go release does not list as GOOS\/GOARCH (linux\/sparc), one without an architecture (linux) and an empty one; on a Build with an empty tag, a tag holding a character other than ASCII letters, digits, \_ and ., or a tag listed twice; and on two Builds of one configuration, the same tags in another order included.]


== #adr("0011") · Load applies defaults, and a Load opts out of one by name <crit-adr-0011>

#ac("qhwgs36baw")[Load fails, naming the options as written and reading nothing, on an OptOut whose Default names none of the constants (OptOut(Default(0), ...)); on one with an empty or blank reason; on one whose scope is malformed for its rule's unit: for Plugin and Templates no import path, for Skip, Fallthrough, NakedReturn, Goto and DocComment no import path and an identifier other than the blank one joined by a dot, with at most one more identifier, a receiver's type, between them, for PackageVar no path.name, for Init no path.init, a package given to a declaration rule included (OptOut(Skip, "10kpm\/gitsqlite", ...)), and for Ignored and Unsafe no import path joined by a slash with a file's name: an empty scope, one of a single element (gen.go), the root itself (.), an absolute path (\/abs\/gen.go), one with an empty, . or .. element (m\/\/gen.go, m\/..\/gen.go, .\/gen.go, ..\/gen.go) and one holding a backslash (m\\gen.go); and on two OptOuts of one rule and one scope, whatever their reasons.]


== #adr("0017") · ssca is proven on fixture modules and on itself <crit-adr-0017>

#ac("hzhh1m1hft")[Every directory under testdata\/conditions holds a module good and a module bad.]

#ac("kac8p0rvwd")[No file of ssca uses panic, time.Now or os.Getenv.]

#ac("a3kcs6p7s8")[No test file of ssca uses time.Sleep, os.Setenv, os.TempDir or reflect.DeepEqual.]

#ac("fsm97vxvz4")[Each package of ssca imports only its listed packages: d9s.ch\/golang-stack\/ssca\/internal\/model only go\/ast, go\/token, go\/types, maps and slices; d9s.ch\/golang-stack\/ssca only cmp, errors, fmt, go\/ast, go\/token, go\/types, path, regexp, slices, strconv, strings, testing, unicode, the engine's packages d9s.ch\/golang-stack\/ssca\/internal\/engine\/chain, d9s.ch\/golang-stack\/ssca\/internal\/engine\/rules and d9s.ch\/golang-stack\/ssca\/internal\/engine\/arch, d9s.ch\/golang-stack\/ssca\/internal\/load and d9s.ch\/golang-stack\/ssca\/internal\/model, a list #acref("sx7qd01vk4") narrows; d9s.ch\/golang-stack\/ssca\/internal\/load only the standard library and d9s.ch\/golang-stack\/ssca\/internal\/model; the engine's packages as #acref("rpc6qdqykp") lists them.]

#ac("nr4cz98y40")[ssca's test files import only standard-library packages other than reflect and unsafe, and d9s.ch\/golang-stack\/ssca: they test through the public API, except the in-package tests of internal\/load, which give the loader a GOROOT file system to count (#adr("0004")).]

#ac("ymrdty3he7")[No file of ssca, the loader and the test files included, uses time.Now, time.Since, time.Until, os.Getenv, os.LookupEnv, os.Environ, or a top-level function of math\/rand or math\/rand\/v2 that draws from the global source (every one but the constructors New, NewSource, NewZipf, NewPCG and NewChaCha8).]

#ac("y0y2htrz1x")[No file of ssca, test files included, uses print, println, fmt.Print, fmt.Printf, fmt.Println or os.Exit: ssca reports only through testing.TB and errors.]

#ac("y1x5nfhs8a")[Package d9s.ch\/golang-stack\/ssca\/internal\/load exports exactly Load, Config and NewConfig; Refusal with its fields Text, Rule, Scope and Markers, a refusal a judge finds; and OptOut with its fields Rule, Scope, Paths and Text, an opt-out as the loader reads it.]

#ac("mfs09jx8ea")[ssca's names follow rules\/go.md: package names are one lower-case word, file names lower-case letters with an optional \_test suffix, and the functions, methods and types of its non-test files MixedCaps without underscores.]

#ac("b192xgbmw5")[No test file of ssca uses os.Chdir, os.Unsetenv, os.Clearenv or os.MkdirTemp: a test changes its directory with t.Chdir, its environment with t.Setenv, and makes temporary directories with t.TempDir.]

#ac("x10pzqw39k")[Package d9s.ch\/golang-stack\/ssca\/internal\/model exports exactly: Module with Fset, Packages, Imported and IsStandard, and NewModule; Package with Path, Name and Files, and NewPackage; File with Name, Syntax, Info and IsTest, and NewFile.]

#ac("deqbvzemtf")[ssca.Load of ssca itself with its one opt-out, OptOut(PackageVar, "d9s.ch\/golang-stack\/ssca\/internal\/load.stdlibs", "spec ADR-0004"), returns no error: no default refuses anything else in ssca, its skips, package-level vars and init functions included; and ssca.Load() without it fails with that var's refusal alone.]

#ac("es0jtr0b7g")[Package d9s.ch\/golang-stack\/ssca\/internal\/load is imported by d9s.ch\/golang-stack\/ssca alone, and d9s.ch\/golang-stack\/ssca\/internal\/model imports neither it nor d9s.ch\/golang-stack\/ssca.]

#ac("xbgws5k30t")[No file of ssca, test files included, references os.Args, os.Stdin, os.Stdout or os.Stderr: ssca reports only through testing.TB and errors, and no test reads the process's arguments.]

#ac("czqsgmddj8")[No function of ssca's non-test files uses recover.]

#ac("b1h4hqdx75")[No function of ssca's non-test files but the loader's Config.context references go\/build.Default, which holds what go\/build read from the environment: the one place it enters ssca turns cgo off.]

#ac("mer9f1wmba")[Every exported function of ssca's non-test files whose name starts with New lies in d9s.ch\/golang-stack\/ssca\/internal or below it: the public package has no constructor, Load being the one way to a Code.]

#ac("c31mhbkypg")[Every type of ssca's non-test files that implements error lies in d9s.ch\/golang-stack\/ssca, and every one whose name ends in Error implements error.]

#ac("wyby9psrnb")[No type of d9s.ch\/golang-stack\/ssca\/internal\/model implements error or fmt.Stringer: the model holds plain values.]


== #adr("0019") · The public package holds the API alone, over an engine of nested areas <crit-adr-0019>

#ac("cgjcahjq3f")[ssca holds its own packages to its areas with Areas, and the rule passes: api, the package d9s.ch\/golang-stack\/ssca, with no surface; engine, the packages inside d9s.ch\/golang-stack\/ssca\/internal\/engine, with a surface api of them for api; nested in engine, chain, the package d9s.ch\/golang-stack\/ssca\/internal\/engine\/chain, with a surface chain of it for api, rules and arch; rules, the package d9s.ch\/golang-stack\/ssca\/internal\/engine\/rules, with a surface rules of it for api and arch; arch, the package d9s.ch\/golang-stack\/ssca\/internal\/engine\/arch, with a surface arch of it for api; load, the package d9s.ch\/golang-stack\/ssca\/internal\/load, with a surface loader of it for api; and model, the package d9s.ch\/golang-stack\/ssca\/internal\/model, with a surface model of it that is public.]

#ac("theag559my")[Every package of ssca lies in an area of #acref("cgjcahjq3f"): the module holds the packages d9s.ch\/golang-stack\/ssca, d9s.ch\/golang-stack\/ssca\/internal\/engine\/chain, d9s.ch\/golang-stack\/ssca\/internal\/engine\/rules, d9s.ch\/golang-stack\/ssca\/internal\/engine\/arch, d9s.ch\/golang-stack\/ssca\/internal\/load and d9s.ch\/golang-stack\/ssca\/internal\/model, and no other.]

#ac("zv0qc6ttty")[No two sibling areas of ssca reach each other: with every surface of #acref("cgjcahjq3f") public, so that no grant refuses a reference, the Areas rule over those areas still passes, allowing no cycle.]

#ac("sx7qd01vk4")[The package d9s.ch\/golang-stack\/ssca imports only testing, which its Check methods take, and what it delegates to: d9s.ch\/golang-stack\/ssca\/internal\/engine\/chain, d9s.ch\/golang-stack\/ssca\/internal\/engine\/rules, d9s.ch\/golang-stack\/ssca\/internal\/engine\/arch, d9s.ch\/golang-stack\/ssca\/internal\/load and d9s.ch\/golang-stack\/ssca\/internal\/model.]

#ac("q8n7z26703")[Every unexported function and method of the non-test files of d9s.ch\/golang-stack\/ssca is a method named engine, which hands the engine the value its type holds, and which seals Option and Selection: the public package declares no helper.]

#ac("sb4wmv433h")[Each package of the engine is imported only by the non-test files of the packages its surface is granted to: d9s.ch\/golang-stack\/ssca\/internal\/engine\/chain by d9s.ch\/golang-stack\/ssca, d9s.ch\/golang-stack\/ssca\/internal\/engine\/rules and d9s.ch\/golang-stack\/ssca\/internal\/engine\/arch; d9s.ch\/golang-stack\/ssca\/internal\/engine\/rules by d9s.ch\/golang-stack\/ssca and d9s.ch\/golang-stack\/ssca\/internal\/engine\/arch; d9s.ch\/golang-stack\/ssca\/internal\/engine\/arch by d9s.ch\/golang-stack\/ssca alone.]

#ac("rpc6qdqykp")[The engine's packages import only the standard library but os, io\/fs, os\/exec, go\/build and net\/..., each other and d9s.ch\/golang-stack\/ssca\/internal\/model: neither the loader nor the public package, so that judging a loaded module touches no file system.]


== #adr("0021") · A Load selects the test shape's markers, Arrange-Act-Assert by default <crit-adr-0021>

#ac("cjwq193e20")[Load fails, naming the options as written and reading nothing, on a Markers whose Convention names none of the constants: Markers(Convention(0)): no convention of markers: name one of the Convention constants; and on more than one Markers option, the same convention twice included: 2 Markers options, and a Load holds its tests to one convention.]


== #adr("0022") · ssca is fetched through a public mirror, so every path it tracks fits a module zip <crit-adr-0022>

#ac("wsrtrr6kj9")[Every path in the git index of ssca's repository, those of its fixture modules and of the directories at its root whose name starts with a dot included, is a file path that module.CheckFilePath of golang.org\/x\/mod accepts: valid UTF-8, not empty, with no double slash and no trailing slash; each element between slashes not empty, not dots alone, not ending in a dot, made only of Unicode letters, ASCII digits, the space and !\#\$%&()+,-.=\@\[\]^\_{}\~; and no element whose part before its first dot is a device name Windows reserves (CON, PRN, AUX, NUL, COM1 to COM9, LPT1 to LPT9), in any case. The paths are read from the index file of versions 2, 3 and 4, with SHA-1 or SHA-256 hashes, as git wrote them; a split or sparse index is reported as unread.]
