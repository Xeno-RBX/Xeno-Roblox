package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"github.com/xeno-workspace/xeno-cli/internal/lint"
)

func main() {
	filePath := flag.String("file", "sample/main.luau", "path to Luau source file")
	flag.Parse()

	data, err := os.ReadFile(*filePath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to read %s: %v\n", *filePath, err)
		os.Exit(1)
	}
	report := lint.CheckSource(string(data))
	out, _ := json.MarshalIndent(report, "", "  ")
	fmt.Println(string(out))
}
