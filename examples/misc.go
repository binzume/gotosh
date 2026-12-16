package main

import (
	"fmt"
	"os"

	"github.com/binzume/gotosh/shell"
)

func main() {
	//  args
	for i := 1; i < shell.NArgs(); i++ {
		fmt.Println("arg", i, shell.Arg(i))
	}

	for i, arg := range os.Args {
		if i != 0 {
			fmt.Println("arg(range)", i, arg)
		}
	}

	shell.SetArgs("hello world", "aaa.txt", "bbb")
	fmt.Println(len(shell.Args()))
	for i, arg := range shell.Args() {
		fmt.Println("shell.Args", i, arg)
	}

	shell.SetArgs(append(shell.Args(), "", "")...)
	for i, arg := range shell.Args() {
		fmt.Println("shell.Args", i, arg)
	}
}
