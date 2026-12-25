// Prints documents and what encoding/csv reads in them.
package main

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"strconv"
	"strings"
)

func answer(document string) string {
	reader := csv.NewReader(strings.NewReader(document))
	reader.Comment = '#'
	out := ""
	for {
		record, err := reader.Read()
		if err == io.EOF {
			return out + "end"
		}
		if err != nil {
			var parse *csv.ParseError
			errors.As(err, &parse)
			kind := "count"
			if parse.Err == csv.ErrBareQuote {
				kind = "bare"
			}
			if parse.Err == csv.ErrQuote {
				kind = "open"
			}
			return out + kind + " " + strconv.Itoa(parse.Line)
		}
		for _, field := range record {
			out += "[" + strings.ReplaceAll(field, "\n", "~") + "]"
		}
		out += ";"
	}
}

func main() {
	written := []string{
		"", "\n", "a", "a,b\n", "a,b\r\nc,d", "a,b\n\nc,d\n", "\"a\"\n",
		"\"a,b\",c\n", "\"a\"\"b\",c\n", "\"a\nb\",c\n", "\"a\r\nb\",c\r\n",
		"a\"b,c\n", "\"a\"b,c\n", "\"a", "a,b\nc\n", "a,b,\n,,\n", "#x,y\na\n",
		"\"\"\n", ",\n", " a, \"b\"\n", "é,ü\n", "\"\"\"\"\n", "a\r\n", "a\r",
	}
	random := rand.New(rand.NewSource(7))
	parts := []string{"a", "b", ",", ",", "\"", "\"", "\n", "\r\n", " ", "é", "#", "\"\""}
	for len(written) < 400 {
		document := ""
		for count := 1 + random.Intn(12); count > 0; count-- {
			document += parts[random.Intn(len(parts))]
		}
		written = append(written, document)
	}
	for _, document := range written {
		shown := strings.NewReplacer("\n", "\\n", "\r", "\\r").Replace(document)
		fmt.Printf("%s\t%s\n", shown, answer(document))
	}
}
