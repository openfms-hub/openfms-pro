package protocol

import (
	"fmt"
	"sync"
)

var (
	registryMu sync.RWMutex
	codecs     = make(map[string]Codec)
)

// Register adds a codec to the global registry.
// Called from codec package init().
func Register(c Codec) {
	registryMu.Lock()
	defer registryMu.Unlock()
	name := c.Name()
	if _, exists := codecs[name]; exists {
		panic(fmt.Sprintf("protocol: duplicate codec registration: %s", name))
	}
	codecs[name] = c
}

// Get returns the codec for a given protocol name.
func Get(name string) (Codec, bool) {
	registryMu.RLock()
	defer registryMu.RUnlock()
	c, ok := codecs[name]
	return c, ok
}

// All returns all registered codecs.
func All() []Codec {
	registryMu.RLock()
	defer registryMu.RUnlock()
	result := make([]Codec, 0, len(codecs))
	for _, c := range codecs {
		result = append(result, c)
	}
	return result
}
