package pwgen

import (
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
)

type Options struct {
	Length        int
	IncluseSymbol bool
	NoAmbiguous   bool
}

const (
	lower   = "abcdefghijklmnopqrstuvwxyz"
	upper   = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	digit   = "0123456789"
	symbols = "!@#$%^&*()-_=+[]{};:,.?"
)

var ambiguous = map[rune]bool{
	'0': true, 'O': true, 'o': true,
	'1': true, 'l': true, 'I': true,
}

func Generate(opts Options) (string, error) {
	if opts.Length <= 0 {
		return "", errors.New("Length must be > 0")
	}

	chars := lower + upper + digit
	if opts.IncluseSymbol {
		chars += symbols
	}

	allowed := make([]rune, 0, len(chars))

	for _, r := range []rune(chars) {
		if opts.NoAmbiguous && ambiguous[r] {
			continue
		}
		allowed = append(allowed, r)
	}

	if len(allowed) == 0 {
		return "", errors.New("character set is empty")
	}
	max := big.NewInt(int64(len(allowed)))
	if max.Sign() <= 0 {
		return "", fmt.Errorf("invalid allowed charset size: %d", len(allowed))
	}

	out := make([]rune, opts.Length)
	for i := 0; i < opts.Length; i++ {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(allowed))))
		if err != nil {
			return "", err
		}
		idx := int(n.Int64())
		if idx < 0 || idx >= len(allowed) {
			return "", fmt.Errorf("random index out of range: %d (len=%d)", idx, len(allowed))
		}
		out[i] = allowed[idx]
	}
	return string(out), nil
}
