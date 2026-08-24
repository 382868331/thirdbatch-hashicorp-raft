package raft

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixRaft002SourceContract(t *testing.T) {
    source, err := os.ReadFile("progress.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "defer close(m.doneCh)") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "close(m.doneCh)") {
        t.Fatalf("mutated source contract is still present")
    }
}
