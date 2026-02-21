package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/neosh11/freelancer-mcp/internal/mcp"
)

var version = "0.1.0"

func main() {
	showVersion := flag.Bool("version", false, "show version and exit")
	flag.Parse()

	if *showVersion {
		fmt.Printf("freelancer-mcp %s\n", version)
		return
	}

	mcp.Version = version
	if err := mcp.Run(os.Stdin, os.Stdout); err != nil {
		fmt.Fprintf(os.Stderr, "mcp runtime error: %v\n", err)
		os.Exit(1)
	}
}
