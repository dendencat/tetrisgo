package game

import "math/rand/v2"

// Bag is a 7-bag randomizer with a one-piece look-ahead queue.
type Bag struct {
	rng   *rand.Rand
	queue []Kind
}

// NewBag creates a bag with the given seed for reproducible tests.
func NewBag(seed uint64) *Bag {
	b := &Bag{
		rng:   rand.New(rand.NewPCG(seed, seed^0x9e3779b97f4a7c15)),
		queue: make([]Kind, 0, NumKinds*2),
	}
	b.refill()
	b.refill() // ensure next is always available
	return b
}

// Next returns the upcoming kind without consuming it.
func (b *Bag) Next() Kind {
	b.ensure()
	return b.queue[0]
}

// Pop removes and returns the next kind.
func (b *Bag) Pop() Kind {
	b.ensure()
	k := b.queue[0]
	b.queue = b.queue[1:]
	b.ensure()
	return k
}

func (b *Bag) ensure() {
	if len(b.queue) < NumKinds {
		b.refill()
	}
}

func (b *Bag) refill() {
	kinds := AllKinds()
	b.rng.Shuffle(len(kinds), func(i, j int) {
		kinds[i], kinds[j] = kinds[j], kinds[i]
	})
	b.queue = append(b.queue, kinds...)
}
