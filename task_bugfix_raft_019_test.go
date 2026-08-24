package raft

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixRaft019SourceContract(t *testing.T) {
    source, err := os.ReadFile("api.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "case r.applyCh <- logFuture:") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "case r.applyCh <=- logFuture:") {
        t.Fatalf("mutated source contract is still present")
    }
}
