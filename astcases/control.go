package astcases

// Logical and flow-control structures.

var Control = []Case{
	{"AndThen", `echo foo && echo bar`},
	{"OrElse", `false || echo ok`},
	{"If", `if true; then echo yes; else echo no; fi`},
	{"ForLoop", `for x in a b c; do echo $x; done`},
	{"WhileLoop", `while false; do echo never; done`},
}
