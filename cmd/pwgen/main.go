package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/patidar05priya/pwgen/internal/pwgen"
)

func main() {
	length := flag.Int("length", 16, "Password length")
	count := flag.Int("count", 1, "How many passwords to generate")
	symbols := flag.Bool("symbols", false, "Include symbols")
	noAmb := flag.Bool("no-ambiguous", false, "Exclude ambiguous characters (0/O, 1/l, etc.)")
	flag.Parse()

	opts := pwgen.Options{
		Length:        *length,
		IncluseSymbol: *symbols,
		NoAmbiguous:   *noAmb,
	}

	if *count <= 0 {
		fmt.Fprintln(os.Stderr, "count must be > 0")
		os.Exit(2)
	}

	for i := 0; i < *count; i++ {
		p, err := pwgen.Generate(opts)
		if err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
		fmt.Println(p)
	}
}
