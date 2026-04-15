package ring

import (
	"fmt"
	"testing"
)

func TestGetNode_BasicRouting(t *testing.T) {
	r := New(150)
	r.AddNode("node-A")
	r.AddNode("node-B")
	r.AddNode("node-C")

	// Every key should route to one of the three nodes
	for i := 0; i < 100; i++ {
		key := fmt.Sprintf("key-%d", i)
		node := r.GetNode(key)
		if node != "node-A" && node != "node-B" && node != "node-C" {
			t.Errorf("key %s routed to unexpected node: %s", key, node)
		}
	}
}

func TestGetNode_Deterministic(t *testing.T) {
	r := New(150)
	r.AddNode("node-A")
	r.AddNode("node-B")
	r.AddNode("node-C")

	// Same key must always go to same node
	for i := 0; i < 10; i++ {
		first := r.GetNode("mykey")
		second := r.GetNode("mykey")
		if first != second {
			t.Error("same key returned different nodes!")
		}
	}
}

func TestReshuffling_ConsistentVsModular(t *testing.T) {
	const numKeys = 10000

	// Generate test keys
	keys := make([]string, numKeys)
	for i := range keys {
		keys[i] = fmt.Sprintf("key-%d", i)
	}

	// --- Consistent hashing ---
	r3 := New(150)
	r3.AddNode("node-A")
	r3.AddNode("node-B")
	r3.AddNode("node-C")

	// Record where each key lives on 3 nodes
	before := make(map[string]string, numKeys)
	for _, k := range keys {
		before[k] = r3.GetNode(k)
	}

	// Add a 4th node
	r3.AddNode("node-D")

	// Count how many keys moved
	moved := 0
	for _, k := range keys {
		if r3.GetNode(k) != before[k] {
			moved++
		}
	}
	consistentPct := float64(moved) / numKeys * 100

	// --- Modular hashing ---
	modBefore := make(map[string]int, numKeys)
	for i, k := range keys {
		modBefore[k] = i % 3
	}
	modMoved := 0
	for i, k := range keys {
		if i%4 != modBefore[k] {
			modMoved++
		}
	}
	modularPct := float64(modMoved) / numKeys * 100

	t.Logf("Keys moved with consistent hashing: %d / %d (%.1f%%)", moved, numKeys, consistentPct)
	t.Logf("Keys moved with modular hashing:    %d / %d (%.1f%%)", modMoved, numKeys, modularPct)

	// Consistent hashing should move far fewer keys than modular
	if consistentPct > 40 {
		t.Errorf("consistent hashing moved too many keys: %.1f%%", consistentPct)
	}
	if modularPct < 60 {
		t.Errorf("expected modular hashing to move many keys, got %.1f%%", modularPct)
	}
}

func TestDistribution(t *testing.T) {
	r := New(150)
	r.AddNode("node-A")
	r.AddNode("node-B")
	r.AddNode("node-C")

	counts := map[string]int{}
	for i := 0; i < 10000; i++ {
		node := r.GetNode(fmt.Sprintf("key-%d", i))
		counts[node]++
	}

	t.Logf("Key distribution across 3 nodes:")
	for node, count := range counts {
		t.Logf("  %s: %d keys (%.1f%%)", node, count, float64(count)/100)
	}
}