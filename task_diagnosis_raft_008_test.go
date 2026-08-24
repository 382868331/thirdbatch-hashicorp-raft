package raft

import (
    "os"
    "strings"
    "testing"
)

func TestTaskDiagnosisRaft008SourceContract(t *testing.T) {
    source, err := os.ReadFile("testing.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if err != nil {") {
        t.Fatalf("expected source contract is missing")
    }
}
