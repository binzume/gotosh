package main

import (
	"fmt"
	"reflect"
	"strconv"
	"strings"

	"github.com/binzume/gotosh/shell"
)

var packageVar = "3"

const packageConst = "4"

func testFunc(x, y int, z string) {
	fmt.Println("testFunc:", x, y, z)
}

// shellVarargs is a reserved name. It refers directly to the remaining "$@" arguments
// after fixed arguments, without copying them into a slice.
// TODO: Support "(args ...shell.Args[int])" style.
func inspectVariadicArgs(a int, shellVarargs ...int) {
	fmt.Println(a, len(shellVarargs))
	for i, v := range shellVarargs {
		fmt.Println(i, v)
	}
}

func addInt(x, y int) int {
	return x + y
}

func concatStr(x, y string) string {
	return x + y
}

func addInt2(x, y int) shell.StatusCode {
	fmt.Println("adding", x, "and", y)
	return shell.StatusCode(x + y)
}

func returnStringAndStatus() (string, shell.StatusCode) {
	return "aaa", 123
}

// Implements strings.Index().
func GOTOSH_FUNC_strings_Index(s, f string) int {
	i := 0
	shell.Do(`case $s in *"$f"*) _prefix=${s%%"$f"*}; i=${#_prefix} ;; *) i=-1 ;; esac`)
	if i < 0 {
		return -1
	}
	return i
}

func returnStringAndStatus2() (shell.StatusCode, string) {
	return 111, "bbb"
}

func returnStringMulti() (shell.TempVarString, shell.TempVarString, shell.TempVarString) {
	return "abc", "def", "ghi"
}

func returnEmptyStruct() struct{} {
	return struct{}{}
}

type Date struct {
	Year, Month, Day int
}

type Person struct {
	Name     string `tag:"name field"`
	Age      int
	Birthday Date
}

func NewPerson(name string, age int) Person {
	// TODO: support "Person{Name: name, Age: age}"
	return Person{name, age, Date{2001, 2, 3}}
}

func (a Person) Hello() {
	fmt.Println("I am " + a.Name + "(" + strconv.Itoa(a.Age) + ").")
	fmt.Println(" ", a.Birthday.Year, a.Birthday.Month, a.Birthday.Day)
}

func runArithmeticExamples() {
	fmt.Println("=== Arithmetic operators and precedence ===")
	fmt.Printf("1 + 2*3 = %d\n", 1+2*3)
	fmt.Printf("(1 + 2) * 3 = %d\n", (1+2)*3)
	fmt.Printf("8 - 3 = %d\n", 8-3)
	fmt.Printf("7 / 2 = %d\n", 7/2)
	fmt.Printf("7 %% 2 = %d\n", 7%2)
	fmt.Printf("2 << 3 = %d\n", 2<<3)
	fmt.Printf("12 >> 2 = %d\n", 12>>2)
	fmt.Printf("6 & 3 = %d\n", 6&3)
	fmt.Printf("4 | 1 = %d\n", 4|1)
	fmt.Printf("7 ^ 3 = %d\n", 7^3)
	// Go gives shifts higher precedence than addition; Bash gives them lower precedence.
	fmt.Printf("1 + (2 << 2) = %d\n", 1+(2<<2))
	fmt.Printf("1 + 2 & 3 = %d\n", 1+2&3)
	fmt.Printf("1 | 2 + 4 = %d\n", 1|2+4)
	fmt.Printf("0b10 * 10 = %d\n", 0b10*10)
	fmt.Printf("0x10 = %d\n", 0x10)
	fmt.Printf("010 (legacy octal) = %d\n", 010)
}

func runIntegerAssignmentExamples() {
	fmt.Println("\n=== Integer assignment operators ===")
	v := 10
	v++
	fmt.Printf("v++ -> %d\n", v)
	v--
	fmt.Printf("v-- -> %d\n", v)
	v -= 123
	fmt.Printf("v -= 123 -> %d\n", v)
	v += 456
	fmt.Printf("v += 456 -> %d\n", v)
	v *= 2
	fmt.Printf("v *= 2 -> %d\n", v)
	v /= 2
	fmt.Printf("v /= 2 -> %d\n", v)
	v %= 10
	fmt.Printf("v %%= 10 -> %d\n", v)
	v <<= 2
	fmt.Printf("v <<= 2 -> %d\n", v)
	v >>= 2
	fmt.Printf("v >>= 2 -> %d\n", v)
	v &= 6
	fmt.Printf("v &= 6 -> %d\n", v)
	v |= 8
	fmt.Printf("v |= 8 -> %d\n", v)
	v ^= 3
	fmt.Printf("v ^= 3 -> %d\n", v)
}

func runPackageScopeExamples() {
	fmt.Println("\n=== Package-level variables and constants ===")
	fmt.Println("package variable:", packageVar+"2")
	fmt.Println("package constant:", packageConst+"2")
}

func runStringLiteralExamples() {
	fmt.Println("\n=== String literals and concatenation ===")
	fmt.Println("raw string:")
	fmt.Println(`raw
	 123
	 456
	 string\n \"$`)
	s := "123" + "abc" + "\"qqq\""
	fmt.Println("escaped string concatenation:", s)
}

func runFunctionCallExamples() {
	fmt.Println("\n=== Function calls and return values ===")
	testFunc(1, 2, "test")
	n := int(111 + 222*3)
	fmt.Printf("addInt(%d, 999) = %d\n", n-444, addInt(n-444, 999))
	fmt.Printf("concatStr(...) = %s\n", concatStr("hello, ", "world"))
	fmt.Printf("addInt2(4, 5) status = %d\n", addInt2(4, 5))
	fmt.Printf("addInt2(6, 7) status = %d\n", addInt2(6, 7))

	msg, status := returnStringAndStatus()
	fmt.Printf("returnStringAndStatus() = %s, %d\n", msg, status)
	status2, msg2 := returnStringAndStatus2()
	fmt.Printf("returnStringAndStatus2() = %d, %s\n", status2, msg2)
	msg3, msg4, msg5 := returnStringMulti()
	fmt.Printf("returnStringMulti() = %s, %s, %s\n", msg3, msg4, msg5)
	fmt.Printf("strings.Index(...) = %d\n", strings.Index("hello, wo rl'\" d!", "l'\" d"))
}

func runVariadicExamples() {
	fmt.Println("\n=== Variadic arguments ===")
	inspectVariadicArgs(1, []int{1, 3, 4, 5, 6}...)
	var a func(a int, b ...int)
	var f2 int
	fmt.Println(reflect.TypeOf(a), reflect.TypeOf(f2))
}

func runStructExamples() {
	fmt.Println("\n=== Struct values, fields, and methods ===")
	p := NewPerson("test", 123)
	d := p
	d.Hello()

	fmt.Println("\n=== Empty struct ===")
	returnEmptyStruct()
	fmt.Println("returnEmptyStruct() completed")
}

func runConditionalExamples() {
	fmt.Println("\n=== Comparisons and logical operators ===")
	if (("") == "a") || (1+1 == 2) {
		fmt.Println("(\"\" == \"a\") || (1+1 == 2) = true")
	} else {
		fmt.Println("(\"\" == \"a\") || (1+1 == 2) = false")
	}

	value := 2
	if value < 0 {
		fmt.Println("if/else if/else = negative")
	} else if value == 0 {
		fmt.Println("if/else if/else = zero")
	} else {
		fmt.Println("if/else if/else = positive")
	}
}

func runForExamples() {
	fmt.Println("\n=== For statements ===")
	for i := 0; i < 3; i++ {
		fmt.Printf("for clause: i = %d\n", i)
	}

	i := 0
	for i < 3 {
		fmt.Printf("condition only: i = %d\n", i)
		i++
	}

	i = 0
	for {
		if i >= 3 {
			break
		}
		fmt.Printf("infinite loop with break: i = %d\n", i)
		i++
	}

	for i := 0; i < 5; i++ {
		if i%2 == 0 {
			continue
		}
		fmt.Printf("continue skips even values: i = %d\n", i)
	}

	// This should also work in shells without array support.
	for index, value := range []int{1, 2, 3, 4, 5} {
		fmt.Printf("range []int: index = %d, value = %d\n", index, value)
	}
}

func main() {
	runArithmeticExamples()
	runIntegerAssignmentExamples()
	runPackageScopeExamples()
	runStringLiteralExamples()
	runFunctionCallExamples()
	runVariadicExamples()
	runStructExamples()
	runConditionalExamples()
	runForExamples()
}
