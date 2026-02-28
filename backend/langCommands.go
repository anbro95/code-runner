package main

var langCommands = map[string]*runCommand{
	"golang": {
		isCompiled:     true,
		compileCommand: "go",
		compileParts:   []string{"build", "main.go"},
		runCommand:     "./main",
		file:           "main.go",
	},
	"java": {
		isCompiled:     true,
		compileCommand: "javac",
		compileParts:   []string{"Main.java"},
		runCommand:     "java",
		runParts:       []string{"Main"},
		file:           "Main.java",
	},
	"python": {
		isCompiled: false,
		runCommand: "python3",
		runParts:   []string{"mainPy.py"},
		file:       "mainPy.py",
	},
}
