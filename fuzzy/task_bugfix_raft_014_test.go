package fuzzy

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixRaft014SourceContract(t *testing.T) {
    source, err := os.ReadFile("verifier.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if len(req.RPCHeader.Addr) > 0 {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if len(req.RPCHeader.Addr) >= 0 {") {
        t.Fatalf("mutated source contract is still present")
    }
}
