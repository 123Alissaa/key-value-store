package ring

import (
	"crypto/md5"
	"fmt"
	"sort"
	"sync"
)

const defaultVirtualNodes = 150

// Ring is a consistent hash ring.
// Each physical node gets `virtualNodes` slots spread around the ring.
type Ring struct {
	mu           sync.RWMutex
	virtualNodes int
	ring         map[uint32]string // hash position → node name
	sorted       []uint32          // sorted list of positions, for binary search
}

func New(virtualNodes int) *Ring {
	if virtualNodes <= 0 {
		virtualNodes = defaultVirtualNodes
	}
	return &Ring{
		virtualNodes: virtualNodes,
		ring:         make(map[uint32]string),
	}
}

// AddNode places a physical node onto the ring at N virtual positions.
// Each virtual position is named "nodename-0", "nodename-1", etc.
// and hashed to get its ring position.
func (r *Ring) AddNode(node string) {
	r.mu.Lock()
	defer r.mu.Unlock()

	for i := 0; i < r.virtualNodes; i++ {
		hash := r.hash(fmt.Sprintf("%s-%d", node, i))
		r.ring[hash] = node
		r.sorted = append(r.sorted, hash)
	}
	sort.Slice(r.sorted, func(i, j int) bool {
		return r.sorted[i] < r.sorted[j]
	})
}

// RemoveNode removes all virtual nodes for a physical node from the ring.
func (r *Ring) RemoveNode(node string) {
	r.mu.Lock()
	defer r.mu.Unlock()

	for i := 0; i < r.virtualNodes; i++ {
		hash := r.hash(fmt.Sprintf("%s-%d", node, i))
		delete(r.ring, hash)
	}

	// Rebuild sorted slice without the removed node's positions
	newSorted := r.sorted[:0]
	for _, h := range r.sorted {
		if r.ring[h] != "" {
			newSorted = append(newSorted, h)
		}
	}
	r.sorted = newSorted
}

// GetNode returns which node owns a given key.
// It hashes the key, then walks clockwise to find the next node on the ring.
func (r *Ring) GetNode(key string) string {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if len(r.sorted) == 0 {
		return ""
	}

	hash := r.hash(key)

	// Binary search: find the first position >= hash
	idx := sort.Search(len(r.sorted), func(i int) bool {
		return r.sorted[i] >= hash
	})

	// If we walked off the end of the ring, wrap around to position 0
	if idx == len(r.sorted) {
		idx = 0
	}

	return r.ring[r.sorted[idx]]
}

// hash returns a uint32 hash of a string using MD5.
// We use the first 4 bytes of the MD5 digest.
func (r *Ring) hash(key string) uint32 {
	h := md5.Sum([]byte(key))
	// Combine 4 bytes into one uint32
	return uint32(h[0])<<24 | uint32(h[1])<<16 | uint32(h[2])<<8 | uint32(h[3])
}