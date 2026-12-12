package main

import (
	"fmt"
	"strconv"
	"strings"
)

func getMessage(name string) string {
	return "hi, " + name + "!"
}

func main() {
	// Slice-based strings.Split and strings.Join are shown in slice_sample.go.
	fmt.Println("=== String values ===")
	s := "gotosh"
	fmt.Println("s =", s)
	fmt.Println("len(s) =", len(s))
	fmt.Println("s[0:4] =", s[0:4])
	fmt.Println("string(s[4]) =", string(s[4]))
	fmt.Println("s + \"!\" =", s+"!")

	fmt.Println("\n=== String transformations ===")
	text := "Go to shell"
	fmt.Println("text =", text)
	fmt.Println("ToUpper =", strings.ToUpper(text))
	fmt.Println("ToLower =", strings.ToLower(text))
	fmt.Println("ReplaceAll =", strings.ReplaceAll(text, "o", "0"))
	fmt.Println("Contains(\"to\") =", strconv.FormatBool(strings.Contains(text, "to")))
	fmt.Println("Contains(\"Go to bash\") =", strconv.FormatBool(strings.Contains(text, "Go to bash")))
	fmt.Println("HasPrefix(\"Go\") =", strconv.FormatBool(strings.HasPrefix(text, "Go")))
	fmt.Println("HasSuffix(\"shell\") =", strconv.FormatBool(strings.HasSuffix(text, "shell")))

	fmt.Println("\n=== Trimming ===")
	fmt.Println("TrimPrefix =", strings.TrimPrefix("prefix: value", "prefix: "))
	fmt.Println("TrimSuffix =", strings.TrimSuffix("value :suffix", " :suffix"))
	fmt.Println("TrimSpace =", strings.TrimSpace("  padded text  "))

	fmt.Println("\n=== Searching and repeating ===")
	fmt.Println("Index(\"hello, world\", \"world\") =", strings.Index("hello, world", "world"))
	fmt.Println("IndexAny(\"gopher\", \"aeiou\") =", strings.IndexAny("gopher", "aeiou"))
	fmt.Println("Repeat(\"go\", 3) =", strings.Repeat("go", 3))

	fmt.Println("\n=== Number/string conversion ===")
	// Parse examples use valid inputs and ignore the error return.
	intValue, _ := strconv.Atoi("12345")
	stringValue := strconv.Itoa(67890)
	fmt.Println("Atoi(\"12345\") =", intValue)
	fmt.Println("Itoa(67890) =", stringValue)
	fmt.Println("FormatBool(true) =", strconv.FormatBool(true))
	fmt.Println("FormatBool(false) =", strconv.FormatBool(false))
	parsedBool, _ := strconv.ParseBool("True")
	fmt.Println("ParseBool(\"True\") =", strconv.FormatBool(parsedBool))
	parsedFalse, _ := strconv.ParseBool("0")
	fmt.Println("ParseBool(\"0\") =", strconv.FormatBool(parsedFalse))
	parsedInt, _ := strconv.ParseInt("-12345", 10, 64)
	fmt.Println("ParseInt(\"-12345\", 10, 64) =", parsedInt)
	parsedFloat, _ := strconv.ParseFloat("3.125", 64)
	fmt.Printf("ParseFloat(\"3.125\", 64) = %.3f\n", parsedFloat)

	fmt.Println("\n=== Formatted output ===")
	fmt.Print("Print + Println: ")
	fmt.Println("Print has no newline; Println ends this line.")
	fmt.Printf("Printf: item %04d\n", 45)
	fmt.Println("Sprint(42, 23) =", fmt.Sprint(42, 23))
	fmt.Println("Sprintf =", fmt.Sprintf("id=%04d", 23))
	fmt.Println("Sprintln output:")
	fmt.Print(fmt.Sprintln("name=", "Go"))

	fmt.Println("\n=== String construction ===")
	fmt.Println("getMessage =", getMessage("Go"))
	dots := ""
	for dots != "....." {
		dots += "."
	}
	fmt.Println("loop-built string =", dots)
}
