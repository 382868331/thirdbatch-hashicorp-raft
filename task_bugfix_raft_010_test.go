package raft

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixRaft010SourceContract(t *testing.T) {
    source, err := os.ReadFile("api.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if err.Error() != \"not found\" {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if err.Error() == \"not found\" {") {
        t.Fatalf("mutated source contract is still present")
    }
}
