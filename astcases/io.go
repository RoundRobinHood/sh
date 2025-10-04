package astcases

// Redirection and pipes.

var IO = []Case{
	{"RedirectOut", `echo hi > out.txt`},
	{"RedirectIn", `cat < in.txt`},
	{"Append", `echo again >> log.txt`},
	{"Pipe", `cat file.txt | grep foo`},
	{"PipeChain", `cat file | grep foo | sort | uniq`},
}
