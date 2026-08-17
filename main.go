package main

import (
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"

	"iso4217/internal/amount"
	"iso4217/internal/codes"
	"iso4217/internal/format"
)

func usage() {
	fmt.Fprintln(os.Stderr, "usage: iso4217 <command> [args]")
	fmt.Fprintln(os.Stderr, "commands:")
	fmt.Fprintln(os.Stderr, "  valid <CODE>              check whether a currency code is valid")
	fmt.Fprintln(os.Stderr, "  minor <CODE>              print the number of minor units (decimals)")
	fmt.Fprintln(os.Stderr, "  fmt <VALUE> <CODE>        format a minor-unit value")
	fmt.Fprintln(os.Stderr, "  add <V1> <C1> <V2> <C2>   add two same-currency amounts")
	fmt.Fprintln(os.Stderr, "  sub <V1> <C1> <V2> <C2>   subtract two same-currency amounts")
	fmt.Fprintln(os.Stderr, "  float <F> <CODE>          convert a float to minor units")
}

// reorderArgs moves every flag (tokens starting with '-') to the front so
// that Go's flag parser, which stops at the first positional argument,
// still sees flags that appear after positionals.
func reorderArgs(args []string) []string {
	var flags, pos []string
	for _, a := range args {
		if strings.HasPrefix(a, "-") && a != "-" {
			flags = append(flags, a)
		} else {
			pos = append(pos, a)
		}
	}
	return append(flags, pos...)
}

func main() {
	args := reorderArgs(os.Args[1:])
	fs := flag.NewFlagSet("iso4217", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	showVersion := fs.Bool("version", false, "print version and exit")
	if err := fs.Parse(args); err != nil {
		usage()
		os.Exit(2)
	}
	if *showVersion {
		fmt.Println("iso4217 1.0.0")
		return
	}

	pos := fs.Args()
	if len(pos) == 0 {
		usage()
		os.Exit(2)
	}

	var err error
	switch pos[0] {
	case "valid":
		err = cmdValid(pos[1:])
	case "minor":
		err = cmdMinor(pos[1:])
	case "fmt":
		err = cmdFmt(pos[1:])
	case "add":
		err = cmdArith(pos[1:], true)
	case "sub":
		err = cmdArith(pos[1:], false)
	case "float":
		err = cmdFloat(pos[1:])
	default:
		usage()
		os.Exit(2)
	}

	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func cmdValid(rest []string) error {
	if len(rest) != 1 {
		return fmt.Errorf("usage: iso4217 valid <CODE>")
	}
	fmt.Println(codes.IsValid(rest[0]))
	return nil
}

func cmdMinor(rest []string) error {
	if len(rest) != 1 {
		return fmt.Errorf("usage: iso4217 minor <CODE>")
	}
	cur, err := codes.Lookup(rest[0])
	if err != nil {
		return err
	}
	fmt.Println(cur.Decimals)
	return nil
}

func cmdFmt(rest []string) error {
	if len(rest) != 2 {
		return fmt.Errorf("usage: iso4217 fmt <VALUE> <CODE>")
	}
	v, err := strconv.ParseInt(rest[0], 10, 64)
	if err != nil {
		return fmt.Errorf("invalid value %q: %v", rest[0], err)
	}
	fmt.Println(format.Format(amount.Amount{Value: v, Code: rest[1]}))
	return nil
}

func cmdArith(rest []string, add bool) error {
	if len(rest) != 4 {
		verb := "add"
		if !add {
			verb = "sub"
		}
		return fmt.Errorf("usage: iso4217 %s <V1> <C1> <V2> <C2>", verb)
	}
	v1, err := strconv.ParseInt(rest[0], 10, 64)
	if err != nil {
		return fmt.Errorf("invalid value %q: %v", rest[0], err)
	}
	v2, err := strconv.ParseInt(rest[2], 10, 64)
	if err != nil {
		return fmt.Errorf("invalid value %q: %v", rest[2], err)
	}
	a := amount.Amount{Value: v1, Code: rest[1]}
	b := amount.Amount{Value: v2, Code: rest[3]}

	var r amount.Amount
	if add {
		r, err = amount.Add(a, b)
	} else {
		r, err = amount.Sub(a, b)
	}
	if err != nil {
		return err
	}
	fmt.Println(format.Format(r))
	return nil
}

func cmdFloat(rest []string) error {
	if len(rest) != 2 {
		return fmt.Errorf("usage: iso4217 float <F> <CODE>")
	}
	f, err := strconv.ParseFloat(rest[0], 64)
	if err != nil {
		return fmt.Errorf("invalid float %q: %v", rest[0], err)
	}
	a, err := amount.FromFloat(f, rest[1])
	if err != nil {
		return err
	}
	fmt.Println(a.Value)
	return nil
}
