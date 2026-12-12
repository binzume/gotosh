// This example exercises pipe.ExecPipe and pipe.ExecPipeOutput.
package main

import (
	"fmt"
	"io"
	"strings"

	"github.com/binzume/gotosh/shell"
	"github.com/binzume/gotosh/shell/pipe"
)

func produce(_ io.Reader, out io.Writer, _ ...string) shell.StatusCode {
	fmt.Fprintln(out, "alpha")
	fmt.Fprintln(out, "beta")
	fmt.Fprintln(out, "gamma")
	return 0
}

func upper(in io.Reader, out io.Writer, _ ...string) shell.StatusCode {
	for {
		line, statusCode := shell.ReadLine(in)
		if statusCode != 0 {
			return 0
		}
		fmt.Fprintln(out, strings.ToUpper(line))
	}
}

func main() {
	pipe.ExecPipe(
		produce,
		upper,
	)

	output, status := pipe.ExecPipeOutput(produce, upper)
	if status != 0 {
		return
	}
	fmt.Println(output)
}
