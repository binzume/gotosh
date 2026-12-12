package pipe

import (
	"io"
	"os"
	"strings"
	"sync"

	"github.com/binzume/gotosh/shell"
)

// Stage is one streaming stage in an ExecPipe. The first two arguments are
// the input reader and output writer. Additional arguments are stage-specific
// values.
type Stage func(in io.Reader, out io.Writer, args ...string) shell.StatusCode

// Bind pairs a stage function with its optional arguments for ExecPipe.
func Bind(fn Stage, args ...string) Stage {
	if fn == nil {
		return nil
	}
	boundArgs := append([]string(nil), args...)
	return func(in io.Reader, out io.Writer, extra ...string) shell.StatusCode {
		stageArgs := make([]string, 0, len(boundArgs)+len(extra))
		stageArgs = append(stageArgs, boundArgs...)
		stageArgs = append(stageArgs, extra...)
		return fn(in, out, stageArgs...)
	}
}

// ExecPipe connects all stages with OS pipes and runs them concurrently. The
// status code follows normal shell pipeline semantics: the last stage's code
// is returned.
func ExecPipe(stages ...Stage) shell.StatusCode {
	return execPipe(os.Stdout, stages...)
}

// ExecPipeOutput connects all stages, captures the final stage's output, and
// returns it with trailing newlines removed, like shell command substitution.
// The status code follows normal shell pipeline semantics.
func ExecPipeOutput(stages ...Stage) (string, shell.StatusCode) {
	if len(stages) == 0 {
		return "", 0
	}

	r, w, err := os.Pipe()
	if err != nil {
		return "", 1
	}

	type readResult struct {
		output []byte
		err    error
	}
	readDone := make(chan readResult, 1)
	go func() {
		defer r.Close()
		output, err := io.ReadAll(r)
		readDone <- readResult{output: output, err: err}
	}()

	status := execPipe(w, stages...)
	_ = w.Close()
	result := <-readDone
	if result.err != nil {
		status = 1
	}
	return strings.TrimRight(string(result.output), "\n"), status
}

func execPipe(output *os.File, stages ...Stage) shell.StatusCode {
	if len(stages) == 0 {
		return 0
	}

	inputs := make([]*os.File, len(stages))
	outputs := make([]*os.File, len(stages))
	statuses := make([]shell.StatusCode, len(stages))
	inputs[0] = os.Stdin
	outputs[len(stages)-1] = output

	var created []*os.File
	for i := 0; i < len(stages)-1; i++ {
		r, w, err := os.Pipe()
		if err != nil {
			for _, f := range created {
				_ = f.Close()
			}
			return 1
		}
		inputs[i+1] = r
		outputs[i] = w
		created = append(created, r, w)
	}

	var wg sync.WaitGroup
	wg.Add(len(stages))
	for i, stage := range stages {
		go func(i int, stage Stage) {
			defer wg.Done()
			if inputs[i] != os.Stdin {
				defer inputs[i].Close()
			}
			if outputs[i] != os.Stdout {
				defer outputs[i].Close()
			}
			if stage == nil {
				statuses[i] = 1
				return
			}
			statuses[i] = stage(inputs[i], outputs[i])
		}(i, stage)
	}

	wg.Wait()
	return statuses[len(statuses)-1]
}
