package raft

import (
    "os"
    "strings"
    "testing"
)

func TestTaskDiagnosisRaft012SourceContract(t *testing.T) {
    source, err := os.ReadFile("config.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if config.ProtocolVersion < protocolMin ||") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if config.ProtocolVersion < protocolMin &&") {
        t.Fatalf("mutated source contract is still present")
    }
}
