package jq

import (
	"errors"
	"testing"

	"github.com/Marlowick/DevTote/internal/core/shell"
)

func TestAnswerPrefersJQStderr(t *testing.T) {
	const detail = "jq: error: syntax error, unexpected IDENT"
	s := State{
		result: shell.Result{Code: 3, Stderr: detail},
		err:    errors.New("exit status 3"),
	}
	got, isError := s.answer()
	if !isError {
		t.Fatal("a failed jq is not marked as an error")
	}
	if got != detail {
		t.Fatalf("answer = %q, want jq's stderr %q", got, detail)
	}
}

func TestAnswerUsesRunErrorWithoutOutput(t *testing.T) {
	s := State{err: errors.New("jq was cancelled")}
	got, isError := s.answer()
	if !isError || got != "jq was cancelled" {
		t.Fatalf("answer = %q, error = %v", got, isError)
	}
}

func TestAnswerOutput(t *testing.T) {
	s := State{result: shell.Result{Stdout: `{"ok": true}` + "\n"}}
	got, isError := s.answer()
	if isError {
		t.Fatal("a successful jq is marked as an error")
	}
	if got != `{"ok": true}`+"\n" {
		t.Fatalf("answer = %q", got)
	}
}
