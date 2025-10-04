package astcases

// Simple command structures — basic commands, arguments, env expansions.

var Simple = []Case{
	{"Echo", `echo hello world`},
	{"EchoEnv", `echo $HOME $USER`},
	{"Cd", `cd /tmp`},
	{"Export", `export PATH=/usr/bin`},
	{"AssignAndEcho", `FOO=bar echo $FOO`},
	{"QuotedArgs", `echo "foo bar" 'baz'`},
}
