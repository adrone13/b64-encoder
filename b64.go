package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

const table = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/"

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
	if len(buf)%6 != 0 {
		padLength = 6 - len(buf)%6
		pad := strings.Repeat("0", padLength)
		buf += pad

		fmt.Println("buffer padded:", buf)
	}

	limit := int(math.Ceil(float64(len(buf)) / 6))

	for i := 0; i < limit; i++ {
		start := i * 6
		end := start + 6

		binB64Char := buf[start:end]

		padding := strings.Repeat(" ", i*6)
		fmt.Printf("%s%s\n", padding, binB64Char)

		n, err := strconv.ParseInt(binB64Char, 2, 64)
		if err != nil {
			panic(err)
		}

		b64Char := string(table[n])
		fmt.Println(n, b64Char)

		sb.WriteString(b64Char)
	}

	if padLength > 0 {
		sb.WriteString(strings.Repeat("=", padLength/2))
	}

	res := sb.String()

	return res
}
