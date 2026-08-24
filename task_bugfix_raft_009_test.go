package raft

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixRaft009SourceContract(t *testing.T) {
    source, err := os.ReadFile("inmem_snapshot.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if version != 1 {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if version == 1 {") {
        t.Fatalf("mutated source contract is still present")
    }
}
