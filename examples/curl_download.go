package main

import (
	"fmt"
	"github.com/binzume/gotosh/shell/curl"
)

func main() {
	err := curl.Download(
		"https://example.com/",
		"curl_download.html",
		"User-Agent: gotosh",
	)
	fmt.Println("error:", err)
}
