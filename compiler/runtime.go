package compiler

import (
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
)

//go:embed runtime
var embeddedRuntime embed.FS

type runtimeDefinition struct {
	ArgTypes []Type   `json:"arg_types"`
	RetTypes []Type   `json:"ret_types"`
	Requires []string `json:"requires,omitempty"`
	Expr     string   `json:"expr,omitempty"`
	Typ      string   `json:"typ,omitempty"`
	Result   string   `json:"result,omitempty"`
	Body     string   `json:"-"`
}

type runtimePackageDefinition struct {
	Types map[Type]Type                `json:"types,omitempty"`
	Funcs map[string]runtimeDefinition `json:"funcs"`
}

type runtimePackageMetadata struct {
	FloatExpressionKind string `json:"float_expression_kind"`
}

// Runtime expression templates support {n} for an argument value, {nQ} for
// its value with surrounding quotes removed, {*n} for its shell variable
// name, and {nF} for its raw float expression. {nR} refers to the nth return
// variable (currently {0R} and {1R}).
func applyRuntimeTemplate(expr string, args []*shExpression, floatExpressionKind string) string {
	expr = strings.ReplaceAll(expr, "{0R}", RET_PREFIX+"0")
	expr = strings.ReplaceAll(expr, "{1R}", RET_PREFIX+"1")
	for i, a := range args {
		value := a.AsValue()
		expr = strings.ReplaceAll(expr, fmt.Sprintf("{%dQ}", i), trimQuote(value))
		expr = strings.ReplaceAll(expr, fmt.Sprintf("{%d}", i), value)
		expr = strings.ReplaceAll(expr, fmt.Sprintf("{*%d}", i), varName(value))
		if a.typ == floatExpressionKind {
			value = a.expr
		}
		expr = strings.ReplaceAll(expr, fmt.Sprintf("{%dF}", i), value)
	}
	return expr
}

func loadRuntimeFS(runtimeFS fs.FS, source string, floatExpressionKind string, defs map[string]runtimeDefinition, types map[Type]Type) error {
	entries, err := fs.ReadDir(runtimeFS, ".")
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		jsonPath := entry.Name()
		pkg := strings.SplitN(strings.TrimSuffix(jsonPath, ".json"), ".", 2)[0]
		data, err := fs.ReadFile(runtimeFS, jsonPath)
		if err != nil {
			return err
		}
		var metadata runtimePackageMetadata
		if err := json.Unmarshal(data, &metadata); err != nil {
			return fmt.Errorf("runtime %s: %w", filepath.Join(source, jsonPath), err)
		}
		if metadata.FloatExpressionKind != "" && metadata.FloatExpressionKind != floatExpressionKind {
			// This definition targets a different float expression kind.
			continue
		}
		var packageDef runtimePackageDefinition
		if err := json.Unmarshal(data, &packageDef); err != nil {
			return fmt.Errorf("runtime %s: %w", filepath.Join(source, jsonPath), err)
		}
		if packageDef.Funcs == nil {
			return fmt.Errorf("runtime %s: missing funcs object", filepath.Join(source, jsonPath))
		}
		for typ, resolved := range packageDef.Types {
			types[typ] = resolved
		}
		funcNames := make([]string, 0, len(packageDef.Funcs))
		for funcName := range packageDef.Funcs {
			funcNames = append(funcNames, funcName)
		}
		sort.Strings(funcNames)
		for _, funcName := range funcNames {
			name := pkg + "." + funcName
			shPath := path.Join(pkg, funcName+".sh")
			def := packageDef.Funcs[funcName]
			if def.Expr != "" && strings.TrimSpace(def.Expr) == "" {
				return fmt.Errorf("runtime %s: func %s has empty expr", filepath.Join(source, jsonPath), funcName)
			}
			if def.Result != "" && def.Result != "stdout" && def.Result != "vars" {
				return fmt.Errorf("runtime %s: func %s has unsupported result %q", filepath.Join(source, jsonPath), funcName, def.Result)
			}
			if def.Expr == "" {
				body, err := fs.ReadFile(runtimeFS, shPath)
				if err != nil {
					return fmt.Errorf("runtime %s: matching %s: %w", source, shPath, err)
				}
				def.Body = string(body)
				if strings.TrimSpace(def.Body) == "" {
					return fmt.Errorf("runtime %s: empty shell body", filepath.Join(source, shPath))
				}
			}
			defs[name] = def
		}
	}
	return nil
}

func (s *state) loadRuntimeDefinitions() error {
	if s.runtimeDefs != nil {
		return nil
	}
	runtimeFS, err := fs.Sub(embeddedRuntime, "runtime")
	if err != nil {
		return err
	}
	defs := map[string]runtimeDefinition{}
	if err := loadRuntimeFS(runtimeFS, "embedded runtime", s.floatExpressionKind, defs, s.types); err != nil {
		return err
	}
	if dirs := os.Getenv("GOTOSH_RUNTIME_DIR"); dirs != "" {
		for _, dir := range filepath.SplitList(dirs) {
			if err := loadRuntimeFS(os.DirFS(dir), dir, s.floatExpressionKind, defs, s.types); err != nil {
				return err
			}
		}
	}
	s.runtimeDefs = defs
	for name, def := range defs {
		expr := def.Expr
		if expr == "" {
			expr = "GOTOSH_RT_" + strings.ReplaceAll(name, ".", "__")
		}
		var applyExpressions func(*shExpression, []*shExpression)
		if def.Expr != "" && (len(def.ArgTypes) > 0 || def.Result == "vars") {
			applyExpressions = func(e *shExpression, args []*shExpression) {
				e.expr = applyRuntimeTemplate(expr, args, s.floatExpressionKind)
			}
		}
		stdout := def.Expr == "" || def.Result == "stdout"
		primaryIdx := 0
		if def.Result == "vars" {
			stdout = false
			primaryIdx = -1
		}
		s.funcs[name] = shExpression{
			expr:             expr,
			typ:              def.Typ,
			argTypes:         def.ArgTypes,
			retTypes:         def.RetTypes,
			primaryIdx:       primaryIdx,
			stdout:           stdout,
			applyExpressions: applyExpressions,
		}
	}
	return nil
}

func (s *state) emitUsedRuntime() {
	var names []string
	for name, def := range s.funcs {
		if def.funcUsed && s.runtimeDefs[name].Body != "" {
			names = append(names, name)
		}
	}
	sort.Strings(names)

	visiting := map[string]bool{}
	emitted := map[string]bool{}
	var emit func(string)
	emit = func(name string) {
		if emitted[name] {
			return
		}
		if visiting[name] {
			return
		}
		def, ok := s.runtimeDefs[name]
		fn, exists := s.funcs[name]
		if !ok || !exists {
			return
		}
		visiting[name] = true
		for _, required := range def.Requires {
			emit(required)
		}
		delete(visiting, name)
		emitted[name] = true

		s.Writeln("")
		s.Writeln(fn.expr + "() {")
		for _, line := range strings.Split(strings.TrimSuffix(def.Body, "\n"), "\n") {
			s.Writeln("  " + line)
		}
		s.Writeln("}")
	}
	for _, name := range names {
		emit(name)
	}
}
