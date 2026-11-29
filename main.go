package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if len(args) > 0 && args[0] == "completion" {
		return runCompletion(args[1:], stdout, stderr)
	}

	fs := flag.NewFlagSet("gentfvars", flag.ContinueOnError)
	fs.SetOutput(stderr)
	jsonPath := fs.String("json", "", "JSON file to convert, for example --json=filename.json")
	fs.Usage = func() {
		fmt.Fprintf(stderr, "Usage: gentfvars --json=<filename>.json\n")
		fmt.Fprintf(stderr, "       gentfvars completion bash|zsh\n\n")
		fmt.Fprintf(stderr, "Converts a JSON object into HCL and writes <filename>.tfvars beside it.\n")
		fmt.Fprintf(stderr, "If that .tfvars file already exists, gentfvars asks before replacing it.\n\n")
		fmt.Fprintf(stderr, "%s\n\n", completionHelp())
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *jsonPath == "" {
		fmt.Fprintln(stderr, "missing --json=<filename>.json")
		fs.Usage()
		return 2
	}
	if fs.NArg() != 0 {
		fmt.Fprintf(stderr, "unexpected arguments: %s\n", strings.Join(fs.Args(), " "))
		fs.Usage()
		return 2
	}

	src, err := os.ReadFile(*jsonPath)
	if err != nil {
		fmt.Fprintf(stderr, "read %s: %s\n", *jsonPath, err)
		return 1
	}
	hclSrc, err := jsonToHCL(src)
	if err != nil {
		fmt.Fprintf(stderr, "%s\n", err)
		return 1
	}
	outPath, err := outputPath(*jsonPath)
	if err != nil {
		fmt.Fprintf(stderr, "%s\n", err)
		return 1
	}

	replaced, ok, err := prepareOutput(outPath, stdin, stderr)
	if err != nil {
		fmt.Fprintf(stderr, "%s\n", err)
		return 1
	}
	if !ok {
		fmt.Fprintf(stderr, "%s was left unchanged\n", outPath)
		return 1
	}
	if err := writeFile(outPath, hclSrc); err != nil {
		fmt.Fprintf(stderr, "write %s: %s\n", outPath, err)
		return 1
	}

	verb := "Wrote"
	if replaced {
		verb = "Overwrote"
	}
	fmt.Fprintf(stdout, "%s %s\n", verb, outPath)
	return 0
}

// prepareOutput reports whether outPath already exists. An existing file is
// replaced only after the user answers yes. ok is false when the write must
// not proceed, and the existing contents are left as they are.
func prepareOutput(outPath string, stdin io.Reader, stderr io.Writer) (replaced bool, ok bool, err error) {
	_, statErr := os.Stat(outPath)
	if statErr != nil {
		if os.IsNotExist(statErr) {
			return false, true, nil
		}
		return false, false, fmt.Errorf("inspect %s: %w", outPath, statErr)
	}

	confirmed, err := confirmOverwrite(outPath, stdin, stderr)
	if err != nil {
		return true, false, err
	}
	return true, confirmed, nil
}

func confirmOverwrite(path string, stdin io.Reader, stderr io.Writer) (bool, error) {
	fmt.Fprintf(stderr, "%s already exists. Overwrite it? [y/N]: ", path)
	reader := bufio.NewReader(stdin)
	line, err := reader.ReadString('\n')
	if err != nil && err != io.EOF {
		return false, fmt.Errorf("read confirmation: %w", err)
	}
	switch strings.ToLower(strings.TrimSpace(line)) {
	case "y", "yes":
		return true, nil
	default:
		return false, nil
	}
}

func writeFile(path string, data []byte) error {
	dir := filepath.Dir(path)
	if dir == "" {
		dir = "."
	}
	tmp, err := os.CreateTemp(dir, ".gentfvars-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)

	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Chmod(0o644); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmpName, path)
}
