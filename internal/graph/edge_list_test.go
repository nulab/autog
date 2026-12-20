package graph

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRemove(t *testing.T) {
	e1 := &Edge{edge: edge{Weight: 1}}
	e2 := &Edge{edge: edge{Weight: 2}}
	e3 := &Edge{edge: edge{Weight: 3}}

	// note that in a real program run an EdgeList should never end up having two pointers to the same item
	el := EdgeList{e1, e2, e3, e2, e2}
	el.Remove(e2)
	assert.Equal(t, EdgeList{e1, e3}, el)
}
