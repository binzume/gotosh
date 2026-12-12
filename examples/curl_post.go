package main

import (
	"fmt"
	"github.com/binzume/gotosh/shell/curl"
)

func main() {
	body, err := curl.Post(
		"https://httpbin.org/post",
		`{"message":"hello"}`,
		"Content-Type: application/json",
		"User-Agent: gotosh",
	)
	fmt.Println("error:", err)
	fmt.Println(body)
}
