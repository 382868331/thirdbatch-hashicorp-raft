package raft

import (
    "os"
    "strings"
    "testing"
)

func TestTaskDiagnosisRaft020SourceContract(t *testing.T) {
    source, err := os.ReadFile("raft.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "case <-stopCh:") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "case <=-stopCh:") {
        t.Fatalf("mutated source contract is still present")
    }
}
