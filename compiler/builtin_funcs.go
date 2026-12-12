package compiler

import (
	"fmt"
	"strconv"
	"strings"
)

// TODO: export types to modify from outside
var InitBuiltInFuncs = func(s *state) {
	pipeCommand := func(e *shExpression, arg []string) {
		commands := make([]string, 0, len(arg))
		for _, command := range arg {
			if command == "" {
				continue
			}
			if !strings.ContainsAny(command, " \t\r\n") {
				command += " 0 1"
			}
			commands = append(commands, command)
		}
		e.expr = strings.Join(commands, " | ")
	}

	s.funcs = map[string]shExpression{
		"nil":   {expr: "0", typ: "VALUE", retTypes: []Type{""}},
		"true":  {expr: "1", typ: "VALUE", retTypes: []Type{"bool"}},
		"false": {expr: "0", typ: "VALUE", retTypes: []Type{"bool"}},
		"pipe.Bind": {retTypes: []Type{"pipe.Stage"}, primaryIdx: 0, applyValues: func(e *shExpression, arg []string) {
			if len(arg) == 0 {
				e.expr = ""
				return
			}
			e.expr = strings.Join(append([]string{arg[0], "0", "1"}, arg[1:]...), " ")
		}},
		"pipe.ExecPipe":       {retTypes: []Type{"StatusCode"}, primaryIdx: -1, applyValues: pipeCommand},
		"pipe.ExecPipeOutput": {retTypes: []Type{"string", "StatusCode"}, stdout: true, applyValues: pipeCommand},
		"shell.Exec":          {retTypes: []Type{"string", "StatusCode"}, stdout: true},
		"shell.Do":            {retTypes: []Type{"StatusCode"}, applyValues: func(e *shExpression, arg []string) { e.expr = strings.TrimSpace(trimQuote(arg[0])) }, primaryIdx: -1},
		"shell.Trap":          {applyValues: func(e *shExpression, arg []string) { e.expr = "trap '" + arg[0] + "' 0 1 2 15" }, primaryIdx: -1},
		"shell.IsShellScript": {expr: "1", typ: "VALUE", retTypes: []Type{"bool"}},

		"shell.SetFloatPrecision": {applyValues: func(e *shExpression, arg []string) {
			if p, err := strconv.Atoi(arg[0]); err == nil && p >= 0 {
				asValueFunc["BC_EXPR"] = func(e *shExpression) string {
					return `$(echo "scale=` + strconv.Itoa(p) + `;` + e.expr + `" | BC_LINE_LENGTH=` + strconv.Itoa(p+10) + ` bc -l)`
				}
			} else {
				asValueFunc["BC_EXPR"] = func(e *shExpression) string { return `$(echo "` + e.expr + `" | bc -l)` }
			}
		}, retTypes: []Type{"struct{:}"}, primaryIdx: -1},
		"shell.Files": {applyValues: func(e *shExpression, arg []string) { e.expr = trimQuote(arg[0]) }, retTypes: []Type{"[]string"}},
		// fmt
		"fmt.Sprintln": {retTypes: []Type{"string"}, applyValues: func(e *shExpression, arg []string) {
			e.expr = "$(echo " + strings.Join(arg, " ") + ")$'\\n'"
		}},
		"fmt.Fprint":   {applyValues: func(e *shExpression, arg []string) { e.expr = "echo -n " + strings.Join(arg[1:], " ") + " >&" + arg[0] }},
		"fmt.Fprintln": {applyValues: func(e *shExpression, arg []string) { e.expr = "echo " + strings.Join(arg[1:], " ") + " >&" + arg[0] }},
		"fmt.Fprintf":  {applyValues: func(e *shExpression, arg []string) { e.expr = "printf " + strings.Join(arg[1:], " ") + " >&" + arg[0] }},
		// strings
		"strings.Split": {retTypes: []Type{"[]string"}, stdout: true, applyValues: func(e *shExpression, arg []string) {
			e.expr = "IFS=" + arg[1] + " _tmp0=(" + trimQuote(arg[0]) + ") ;echo \"${_tmp0[@]}\""
		}},
		// os
		"os.Stdin":  {expr: "0", typ: "VALUE", retTypes: []Type{"*os.File"}},
		"os.Stdout": {expr: "1", typ: "VALUE", retTypes: []Type{"*os.File"}},
		"os.Stderr": {expr: "1", typ: "VALUE", retTypes: []Type{"*os.File"}},
		"os.Args":   {expr: `"$0" "$@"`, typ: "VALUE", retTypes: []Type{"[]string"}},
		"os.Getenv": {applyValues: func(e *shExpression, arg []string) {
			e.expr = "\"${" + trimQuote(arg[0]) + "}\""
		}, retTypes: []Type{"string"}},
		"os.Setenv": {applyValues: func(e *shExpression, arg []string) {
			e.expr = "export " + trimQuote(arg[0]) + "=" + arg[1]
		}},
		"reflect.TypeOf": {retTypes: []Type{"string"}, applyValues: func(e *shExpression, arg []string) { e.expr = `"` + string(s.vars[varName(arg[0])].Type) + `"` }},
		// TODO: cast
		"int":              {expr: "printf '%.0f' {0}", retTypes: []Type{"int"}, stdout: true, template: true},
		"byte":             {retTypes: []Type{"int"}},
		"float32":          {retTypes: []Type{"float32"}},
		"float64":          {retTypes: []Type{"float64"}},
		"string":           {retTypes: []Type{"string"}},
		"shell.StatusCode": {retTypes: []Type{"int"}},
		// slice
		"len": {retTypes: []Type{"int"}, applyExpressions: func(e *shExpression, args []*shExpression) {
			if len(args) > 0 && len(args[0].retTypes) > 0 {
				if args[0].expr == "" && s.IsType(args[0].retTypes[0], TYPE_MAP) {
					e.expr = fmt.Sprint(len(args[0].values) / 2)
				} else if args[0].expr == "" && s.IsType(args[0].retTypes[0], TYPE_ARRAY) {
					e.expr = fmt.Sprint(len(args[0].values))
				} else if s.IsType(args[0].retTypes[0], TYPE_MAP) {
					e.expr = "${#" + varName(args[0].expr) + "[@]}"
				} else {
					e.expr = "${#" + strings.Trim(trimQuote(args[0].expr), "${}@") + "}"
				}
			}
		}},
		"append": {retTypes: []Type{"[]any"}},
	}
}
