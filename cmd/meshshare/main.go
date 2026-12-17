package main

import (
	"fmt"
	"io"
	"os"

	"github.com/faheem1251/meshshare/internal/manifest"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		printUsage(stdout)
		return 0
	}

	switch args[0] {
	case "create":
		err := createManifest(args[1:], stdout)

		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}

	case "seed", "download":
		if err := transfer(args, stdout, stderr); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
	case "help":
		printUsage(stdout)

	default:
		fmt.Fprintln(stderr, "Unknown command")
		return 2
	}

	return 0
}

func createManifest(args []string, out io.Writer) error {
	if len(args) != 1 {
		return fmt.Errorf("usage: meshshare create <filename>")
	}

	info, err := os.Stat(args[0])

	if err != nil {
		return fmt.Errorf("cannot access file: %w", err)
	}

	if !info.Mode().IsRegular() {
		return fmt.Errorf("path must be a regular file")
	}

	m, err := manifest.Generate(args[0])
	if err != nil {
		return err
	}
	if err = manifest.Save(m, args[0]+".mesh"); err != nil {
		return err
	}
	fmt.Fprintln(out, "File name:", info.Name())
	fmt.Fprintln(out, "File size:", info.Size(), "bytes")

	return nil
}

func printUsage(out io.Writer) {
	fmt.Fprintln(out, "MeshShare - P2P File Sharing Engine")
	fmt.Fprintln(out, "Commands: create, seed, download, help")
}
