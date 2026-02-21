package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/neosh11/freelancer-mcp/internal/mcp"
	"github.com/neosh11/freelancer-mcp/internal/settingsui"
)

var version = "0.1.0"

func main() {
	if len(os.Args) > 1 && os.Args[1] == "settings" {
		if err := settingsui.Run(); err != nil {
			fmt.Fprintf(os.Stderr, "settings UI error: %v\n", err)
			os.Exit(1)
		}
		return
	}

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
