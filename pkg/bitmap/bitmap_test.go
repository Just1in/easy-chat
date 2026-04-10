package bitmap

import (
	"testing"
)

func TestLoad(t *testing.T) {
	b := NewBitmap(10)
	b.Set("aaaa")
	b.Set("bbbb")
	b.Set("cccc")
	b.Set("dddd")
	b.Set("ddd1")
	b.Set("ddd2")
	b.Set("ddd3")
	b.Set("ddd4")
	b.Set("ddd5")

	for _, byt := range b.bits {
		t.Logf("%b,%v\n", byt, byt)
	}
}
