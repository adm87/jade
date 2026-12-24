package slotmap

import (
	"iter"
	"math"
	"slices"
)

const maxSlots = min(math.MaxUint32, math.MaxInt)

type slot struct {
	pos     uint32
	next    uint32
	version uint32
}

// Key finds a value in a SlotMap. The zero Key is never valid.
type Key struct {
	index   uint32
	version uint32
}

// Unpack turns a packed uint64 back into a Key.
func Unpack(packed uint64) Key {
	return Key{
		index:   uint32(packed & math.MaxUint32),
		version: uint32(packed >> 32),
	}
}

// Pack fits k into a uint64 so it can be stored elsewhere.
func (k Key) Pack() uint64 {
	return uint64(k.version)<<32 | uint64(k.index)
}

// SlotMap holds values under keys that stop working once the value is deleted.
// Its zero value is ready to use.
type SlotMap[T any] struct {
	slots   []slot
	values  []T
	slotOf  []uint32
	head    uint32
	retired int
}

// New makes room for capacity values up front.
func New[T any](capacity int) *SlotMap[T] {
	s := &SlotMap[T]{}
	s.Grow(capacity)
	return s
}

// Len returns the number of values in the map.
func (s *SlotMap[T]) Len() int {
	return len(s.values)
}

// Cap returns how many values the map can hold before it has to grow.
func (s *SlotMap[T]) Cap() int {
	return max(len(s.slots)-1-s.retired, 0)
}

// Insert adds value and returns a new key for it, growing the map if it's full.
func (s *SlotMap[T]) Insert(value T) Key {
	if s.head == 0 {
		s.Grow(growBy(len(s.slots)))
	}

	index := s.head
	sl := &s.slots[index]
	s.head = sl.next

	sl.version++
	sl.pos = slotIndex(len(s.values))
	s.values = append(s.values, value)
	s.slotOf = append(s.slotOf, index)
	return Key{index: index, version: sl.version}
}

// Get reports false once k's value is deleted.
func (s *SlotMap[T]) Get(k Key) (T, bool) {
	var zero T
	if k.index == 0 || k.index >= slotIndex(len(s.slots)) {
		return zero, false
	}
	sl := &s.slots[k.index]
	if sl.version != k.version || sl.version&1 == 0 {
		return zero, false
	}
	return s.values[sl.pos], true
}

// GetPtr returns a pointer to the value, or nil if k's value is deleted.
// The pointer is only valid until the next Insert, Delete or Grow.
func (s *SlotMap[T]) GetPtr(k Key) (*T, bool) {
	if k.index == 0 || k.index >= slotIndex(len(s.slots)) {
		return nil, false
	}
	sl := &s.slots[k.index]
	if sl.version != k.version || sl.version&1 == 0 {
		return nil, false
	}
	return &s.values[sl.pos], true
}

// Set replaces the value under k and reports false if k's value is deleted.
func (s *SlotMap[T]) Set(k Key, value T) bool {
	if k.index == 0 || k.index >= slotIndex(len(s.slots)) {
		return false
	}
	sl := &s.slots[k.index]
	if sl.version != k.version || sl.version&1 == 0 {
		return false
	}
	s.values[sl.pos] = value
	return true
}

// Delete removes k's value and returns it, or reports false if it was already deleted.
// Keys for the deleted value stop working.
func (s *SlotMap[T]) Delete(k Key) (T, bool) {
	var zero T
	if k.index == 0 || k.index >= slotIndex(len(s.slots)) {
		return zero, false
	}
	sl := &s.slots[k.index]
	if sl.version != k.version || sl.version&1 == 0 {
		return zero, false
	}
	old := s.values[sl.pos]

	// Move the last value into the hole so values stay packed.
	last := len(s.values) - 1
	s.values[sl.pos] = s.values[last]
	s.slotOf[sl.pos] = s.slotOf[last]
	s.slots[s.slotOf[sl.pos]].pos = sl.pos
	s.values[last] = zero
	s.values = s.values[:last]
	s.slotOf = s.slotOf[:last]

	sl.version++
	if sl.version == math.MaxUint32-1 {
		// One more use would wrap the version and bring old keys back.
		s.retired++
		return old, true
	}
	sl.next = s.head
	s.head = k.index
	return old, true
}

// All yields in no particular order. Deleting the current key during All is safe.
func (s *SlotMap[T]) All() iter.Seq2[Key, T] {
	return func(yield func(Key, T) bool) {
		// Walk backwards, so deleting the current value only moves one already
		// visited. Read s.values fresh each time, since an Insert may have grown it.
		for i := range slices.Backward(s.values) {
			if i >= len(s.values) {
				continue
			}
			index := s.slotOf[i]
			if !yield(Key{index: index, version: s.slots[index].version}, s.values[i]) {
				return
			}
		}
	}
}

// Grow adds room for n more values.
func (s *SlotMap[T]) Grow(n int) {
	if n <= 0 {
		return
	}
	if len(s.slots) == 0 {
		s.slots = append(s.slots, slot{})
	}
	if n > maxSlots-len(s.slots) {
		panic("slotmap: too many slots")
	}

	oldLen := slotIndex(len(s.slots))
	s.slots = append(s.slots, make([]slot, n)...)
	newTail := slotIndex(len(s.slots) - 1)

	for i := oldLen; i < newTail; i++ {
		s.slots[i].next = i + 1
	}

	// Put the new free slots in front of the old ones.
	s.slots[newTail].next = s.head
	s.head = oldLen

	s.values = slices.Grow(s.values, s.Cap()-len(s.values))
	s.slotOf = slices.Grow(s.slotOf, s.Cap()-len(s.slotOf))
}

func growBy(slots int) int {
	return max(min(slots, maxSlots-slots), 1)
}

func slotIndex(n int) uint32 {
	if n < 0 || n > maxSlots {
		panic("slotmap: too many slots")
	}
	return uint32(n)
}
