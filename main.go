package main

import (
	"fmt"
	"math"
	"strconv"
)

var table = map[int]string{
	0: "A",
	1: "B",
	2: "C",
	3: "D",
	4: "E",
	5: "F",
	6: "G",
	7: "H",
	8: "I",
	9: "J",
	10: "K",
	11: "L",
	12: "M",
	13: "N",
	14: "O",
	15: "P",
	16: "Q",
	17: "R",
	18: "S",
	19: "T",
	20: "U",
	21: "V",
	22: "W",
	23: "X",
	24: "Y",
	25: "Z",
	26: "a",
	27: "b",
	28: "c",
	29: "d",
	30: "e",
	31: "f",
	32: "g",
	33: "h",
	34: "i",
	35: "j",
	36: "k",
	37: "l",
	38: "m",
	39: "n",
	40: "o",
	41: "p",
	42: "q",
	43: "r",
	44: "s",
	45: "t",
	46: "u",
	47: "v",
	48: "w",
	49: "x",
	50: "y",
	51: "z",
	52: "0",
	53: "1",
	54: "2",
	55: "3",
	56: "4",
	57: "5",
	58: "6",
	59: "7",
	60: "8",
	61: "9",
	62: "+",
	63: "/",
}

type Base62Encoder struct{}

func (b *Base62Encoder) Encode(s string) string {
	return ""
}


func main() {
	// inputString := "Man"
	inputString := "a"

	buf := ""
	for i := range inputString {
		char := inputString[i]
		bin := fmt.Sprintf("%08b", inputString[i])

		fmt.Println(i, ":", char, ":", bin)

		buf += bin
	}

	fmt.Println("buffer:", buf, "buffer len:", len(buf))

	padLength := 0
	if len(buf) % 6 != 0 {
		padLength = 6 - len(buf) % 6
		fmt.Println("pad length:", padLength)
		pad := pad("0", padLength)

		buf += pad
	}

	fmt.Println("pad length:", padLength, "padded buffer:", buf, len(buf), len(buf) % 6)

	res := ""

	limit := int(math.Ceil(float64(len(buf))/6))

	for i := 0; i < limit; i++ {
		start := i*6
		end := start+6

		binB64Char := buf[start:end]

		pad := pad(" ", i*6)
		fmt.Printf("%s%s\n", pad, binB64Char)


		n, err :=  strconv.ParseInt(binB64Char, 2, 64)
		if err != nil {
			panic(err)
		}

		b64Char := table[int(n)]
		fmt.Println(n, b64Char)

		res += b64Char
	}

	res += pad("=", padLength/2)

	fmt.Println("Base64 result:", res)
}

func pad(char string, n int) string {
	p := ""
	for j := 0; j < n; j++ {
		p += char
	}
	return p
}

