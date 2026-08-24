package fuzzy

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixRaft007SourceContract(t *testing.T) {
    source, err := os.ReadFile("cluster.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if err := n.store.GetLog(i, &nEntry); err != nil {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if err := n.store.GetLog(i, &nEntry); err == nil {") {
        t.Fatalf("mutated source contract is still present")
    }
}
