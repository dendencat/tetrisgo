package game

import "testing"

func TestBagFourteenIsTwoOfEach(t *testing.T) {
	b := NewBag(42)
	counts := map[Kind]int{}
	for i := 0; i < 14; i++ {
		counts[b.Pop()]++
	}
	for _, k := range AllKinds() {
		if counts[k] != 2 {
			t.Fatalf("kind %d count=%d want 2", k, counts[k])
		}
	}
}

func TestBagNextDoesNotConsume(t *testing.T) {
	b := NewBag(1)
	n1 := b.Next()
	n2 := b.Next()
	if n1 != n2 {
		t.Fatalf("Next mutated queue: %v vs %v", n1, n2)
	}
	if b.Pop() != n1 {
		t.Fatal("Pop should match Next")
	}
}
