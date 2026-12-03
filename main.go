package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"text/tabwriter"

	"github.com/ethereum/go-ethereum/accounts/abi"
)

func readABI(path string) (abi.ABI, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return abi.ABI{}, err
	}
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 || raw[0] != '[' {
		return abi.ABI{}, fmt.Errorf("%s: expected a JSON ABI array", path)
	}
	var contract abi.ABI
	if err := json.Unmarshal(raw, &contract); err != nil {
		return abi.ABI{}, fmt.Errorf("%s: %w", path, err)
	}
	return contract, nil
}

func compare(old, new decoded) (string, int) {
	var out strings.Builder
	fmt.Fprintln(&out, old.signature)
	table := tabwriter.NewWriter(&out, 0, 4, 2, ' ', 0)
	fmt.Fprintln(table, "FIELD\tOLD\tNEW\tRESULT")
	code := 0
	for i, a := range old.fields {
		b := new.fields[i]
		label, result := a.name, "same"
		if label != b.name {
			label += " -> " + b.name
		}
		if a != b {
			code = 1
			result = "changed"
		}
		fmt.Fprintf(table, "%s\t%s\t%s\t%s\n", label, a.value, b.value, result)
	}
	table.Flush()
	return out.String(), code
}

func side(label string, d decoded, err error) string {
	var out strings.Builder
	if err != nil {
		fmt.Fprintf(&out, "%s: decode failed: %v\n", label, err)
		return out.String()
	}
	fmt.Fprintf(&out, "%s: %s\n", label, d.signature)
	for _, f := range d.fields {
		fmt.Fprintf(&out, "  %s = %s\n", f.name, f.value)
	}
	return out.String()
}

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("evm-log-diff", flag.ContinueOnError)
	fs.SetOutput(stderr)
	oldFile := fs.String("old", "", "old contract ABI array (JSON)")
	newFile := fs.String("new", "", "new contract ABI array (JSON)")
	logFile := fs.String("log", "", "one Ethereum receipt log (JSON)")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if *oldFile == "" || *newFile == "" || *logFile == "" || fs.NArg() != 0 {
		fs.Usage()
		return 2
	}
	oldABI, err := readABI(*oldFile)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	newABI, err := readABI(*newFile)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	raw, err := os.ReadFile(*logFile)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	var log eventLog
	if err := json.Unmarshal(raw, &log); err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	if len(log.Topics) < 1 || len(log.Topics) > 4 || log.Data == nil {
		fmt.Fprintln(stderr, "expected one non-anonymous log with 1–4 topics and a hex data field")
		return 2
	}
	old, oldErr := decode(oldABI, log)
	new, newErr := decode(newABI, log)
	var report string
	var code int
	if oldErr != nil || newErr != nil {
		report = side("OLD", old, oldErr) + side("NEW", new, newErr)
		code = 2
	} else {
		report, code = compare(old, new)
	}
	if _, err = io.WriteString(stdout, report); err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	return code
}

func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }
