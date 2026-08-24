package fuzzy

import (
    "os"
    "strings"
    "testing"
)

func TestTaskDiagnosisRaft004SourceContract(t *testing.T) {
    source, err := os.ReadFile("cluster.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if rn.name == name {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if rn.name != name {") {
        t.Fatalf("mutated source contract is still present")
    }
}
