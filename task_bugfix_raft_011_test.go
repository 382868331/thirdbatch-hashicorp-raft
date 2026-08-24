package raft

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixRaft011SourceContract(t *testing.T) {
    source, err := os.ReadFile("testing.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if t.LocalAddr() == a {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if t.LocalAddr() != a {") {
        t.Fatalf("mutated source contract is still present")
    }
}
