package compiler

import (
	"fmt"
	"strconv"
	"strings"
)

var InitBuiltInFuncs = func(s *state) {
	pipeCommand := func(e *shExpression, args []*shExpression) {
		arg := s.callValues(args, nil)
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
		"pipe.Bind": {retTypes: []Type{"pipe.Stage"}, primaryIdx: 0, applyExpressions: func(e *shExpression, args []*shExpression) {
			arg := s.callValues(args, nil)
			if len(arg) == 0 {
				e.expr = ""
				return
			}
			e.expr = strings.Join(append([]string{arg[0], "0", "1"}, arg[1:]...), " ")
		}},
		"pipe.ExecPipe":       {retTypes: []Type{"StatusCode"}, primaryIdx: -1, applyExpressions: pipeCommand},
		"pipe.ExecPipeOutput": {retTypes: []Type{"string", "StatusCode"}, stdout: true, applyExpressions: pipeCommand},
		"shell.Exec":          {retTypes: []Type{"string", "StatusCode"}, stdout: true},
		"shell.SetFloatPrecision": {applyExpressions: func(e *shExpression, args []*shExpression) {
			arg := s.callValues(args, nil)
			if p, err := strconv.Atoi(arg[0]); err == nil && p >= 0 {
				asValueFunc["BC_EXPR"] = func(e *shExpression) string {
					return `$(echo "scale=` + strconv.Itoa(p) + `;` + e.expr + `" | BC_LINE_LENGTH=` + strconv.Itoa(p+10) + ` bc -l)`
				}
			} else {
				asValueFunc["BC_EXPR"] = func(e *shExpression) string { return `$(echo "` + e.expr + `" | bc -l)` }
			}
		}, retTypes: []Type{"struct{:}"}, primaryIdx: -1},
		// fmt
		"fmt.Sprintln": {retTypes: []Type{"string"}, applyExpressions: func(e *shExpression, args []*shExpression) {
			arg := s.callValues(args, nil)
			e.expr = "$(echo " + strings.Join(arg, " ") + ")$'\\n'"
		}},
		"fmt.Fprint": {applyExpressions: func(e *shExpression, args []*shExpression) {
			arg := s.callValues(args, nil)
			e.expr = "echo -n " + strings.Join(arg[1:], " ") + " >&" + arg[0]
		}},
		"fmt.Fprintln": {applyExpressions: func(e *shExpression, args []*shExpression) {
			arg := s.callValues(args, nil)
			e.expr = "echo " + strings.Join(arg[1:], " ") + " >&" + arg[0]
		}},
		"fmt.Fprintf": {applyExpressions: func(e *shExpression, args []*shExpression) {
			arg := s.callValues(args, nil)
			e.expr = "printf " + strings.Join(arg[1:], " ") + " >&" + arg[0]
		}},
		"reflect.TypeOf": {retTypes: []Type{"string"}, applyExpressions: func(e *shExpression, args []*shExpression) {
			arg := s.callValues(args, nil)
			e.expr = `"` + string(s.vars[varName(arg[0])].Type) + `"`
		}},
		// cast
		"int": {expr: "printf '%.0f'", retTypes: []Type{"int"}, stdout: true},
		// slice
		"len": {retTypes: []Type{"int"}, applyExpressions: func(e *shExpression, args []*shExpression) {
			if len(args) > 0 && len(args[0].retTypes) > 0 {
				if isVariadicType(args[0].retTypes[0]) {
					e.expr = "$#"
				} else if args[0].expr == "" && s.IsType(args[0].retTypes[0], TYPE_MAP) {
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
