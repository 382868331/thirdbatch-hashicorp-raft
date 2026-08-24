package raft

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixRaft006SourceContract(t *testing.T) {
    source, err := os.ReadFile("inmem_store.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if i.lowIndex == 0 {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if i.lowIndex != 0 {") {
        t.Fatalf("mutated source contract is still present")
    }
}
