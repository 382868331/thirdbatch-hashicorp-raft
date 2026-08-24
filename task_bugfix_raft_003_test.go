package raft

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixRaft003SourceContract(t *testing.T) {
    source, err := os.ReadFile("raft.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "req.SnapshotVersion > SnapshotVersionMax {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "req.SnapshotVersion >= SnapshotVersionMax {") {
        t.Fatalf("mutated source contract is still present")
    }
}
