package main

import (
	"fmt"
	"strconv"
	"strings"
)

const b64Table = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/"

const b64CharBits = 6

func EncodeB64(s string) string {
	var sb strings.Builder
	for i := range s {
		char := s[i]
		bin := fmt.Sprintf("%08b", s[i])
		sb.WriteString(bin)

		fmt.Println("Char:", string(char), "ASCII:", char, "Bin:", bin)
	}

	buf := sb.String()
	sb.Reset()

	fmt.Println(buf, "len:", len(buf))

	padLength := 0
	if len(buf)%b64CharBits != 0 {
		padLength = b64CharBits - len(buf)%b64CharBits
		pad := strings.Repeat("0", padLength)
		buf += pad

		fmt.Println("buffer padded:", buf)
	}

	for i := 0; i < len(buf)/b64CharBits; i++ {
		start := i * b64CharBits
		end := start + b64CharBits

		binB64Char := buf[start:end]

		padding := strings.Repeat(" ", i*b64CharBits)
		fmt.Printf("%s%s\n", padding, binB64Char)

		n, err := strconv.ParseInt(binB64Char, 2, 64)
		if err != nil {
			panic(err)
		}

		b64Char := string(b64Table[n])
		fmt.Println(n, b64Char)

		sb.WriteString(b64Char)
	}

	if padLength > 0 {
		sb.WriteString(strings.Repeat("=", padLength/2))
	}

	res := sb.String()

	return res
}
