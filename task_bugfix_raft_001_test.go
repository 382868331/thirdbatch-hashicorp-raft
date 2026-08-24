package raft

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixRaft001SourceContract(t *testing.T) {
    source, err := os.ReadFile("transport.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "r.RespChan <- RPCResponse{resp, err}") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "r.RespChan <=- RPCResponse{resp, err}") {
        t.Fatalf("mutated source contract is still present")
    }
}
