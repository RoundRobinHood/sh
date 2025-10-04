package astcases

// Compound and grouping syntax.

var Compound = []Case{
	{"Subshell", `(echo one; echo two)`},
	{"Background", `sleep 5 &`},
	{"Group", `{ echo inside; echo block; }`},
	{"Nested", `(cd /tmp && echo $PWD)`},
}
