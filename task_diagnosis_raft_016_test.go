package raft

import (
    "os"
    "strings"
    "testing"
)

func TestTaskDiagnosisRaft016SourceContract(t *testing.T) {
    source, err := os.ReadFile("file_snapshot.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if logOutput == nil {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if logOutput != nil {") {
        t.Fatalf("mutated source contract is still present")
    }
}
