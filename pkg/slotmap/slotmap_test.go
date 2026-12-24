package slotmap

import (
	"maps"
	"math"
	"testing"
)

func TestZeroValue(t *testing.T) {
	var s SlotMap[string]

	if _, ok := s.Get(Key{}); ok {
		t.Error("Get(Key{}) found a value in an empty map")
	}

	k := s.Insert("a")
	if k == (Key{}) {
		t.Error("Insert returned the zero Key")
	}
	if got, ok := s.Get(k); !ok || got != "a" {
		t.Errorf("Get = %q, %v, want %q, true", got, ok, "a")
	}
}

func TestOperations(t *testing.T) {
	s := New[string](0)
	a := s.Insert("a")
	b := s.Insert("b")
	c := s.Insert("c")

	if got, ok := s.Delete(b); !ok || got != "b" {
		t.Fatalf("Delete(b) = %q, %v, want %q, true", got, ok, "b")
	}
	if !s.Set(c, "c2") {
		t.Fatal("Set(c) = false")
	}

	tests := []struct {
		name string
		key  Key
		want string
		ok   bool
	}{
		{"kept", a, "a", true},
		{"deleted", b, "", false},
		{"moved and set", c, "c2", true},
		{"zero key", Key{}, "", false},
		{"out of range", Key{index: 99, version: 1}, "", false},
		{"wrong version", Key{index: a.index, version: a.version + 2}, "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := s.Get(tt.key)
			if got != tt.want || ok != tt.ok {
				t.Errorf("Get = %q, %v, want %q, %v", got, ok, tt.want, tt.ok)
			}

			p, ok := s.GetPtr(tt.key)
			if ok != tt.ok || (p != nil) != tt.ok {
				t.Errorf("GetPtr = %v, %v, want ok %v", p, ok, tt.ok)
			}
		})
	}

	if s.Set(b, "x") {
		t.Error("Set on a deleted key = true")
	}
	if _, ok := s.Delete(b); ok {
		t.Error("Delete twice = true")
	}
	if got := s.Len(); got != 2 {
		t.Errorf("Len = %d, want 2", got)
	}
}

func TestSlotReuse(t *testing.T) {
	s := New[int](1)
	old := s.Insert(1)
	s.Delete(old)

	reused := s.Insert(2)
	if reused.index != old.index {
		t.Fatalf("Insert used slot %d, want freed slot %d", reused.index, old.index)
	}
	if _, ok := s.Get(old); ok {
		t.Error("old key finds the new value")
	}
	if got, _ := s.Get(reused); got != 2 {
		t.Errorf("Get(reused) = %d, want 2", got)
	}
}

func TestPackRoundTrip(t *testing.T) {
	var s SlotMap[int]
	s.Insert(0)
	k := s.Insert(1)

	if got := Unpack(k.Pack()); got != k {
		t.Errorf("Unpack(Pack()) = %+v, want %+v", got, k)
	}
}

func TestAll(t *testing.T) {
	s := New[int](0)
	want := map[Key]int{}
	for i := range 5 {
		want[s.Insert(i)] = i
	}

	got := maps.Collect(s.All())
	if !maps.Equal(got, want) {
		t.Fatalf("All = %v, want %v", got, want)
	}

	for k, v := range s.All() {
		if v%2 == 0 {
			s.Delete(k)
		}
	}
	if got := s.Len(); got != 2 {
		t.Errorf("Len after deleting evens = %d, want 2", got)
	}
	for _, v := range s.All() {
		if v%2 == 0 {
			t.Errorf("All still yields %d", v)
		}
	}

	visited := 0
	for range s.All() {
		visited++
		break
	}
	if visited != 1 {
		t.Errorf("All kept going after break: %d", visited)
	}
}

func TestGrow(t *testing.T) {
	tests := []struct {
		name    string
		initial int
		grow    int
		want    int
	}{
		{"zero", 0, 0, 0},
		{"negative", 0, -3, 0},
		{"from empty", 0, 4, 4},
		{"adds to capacity", 2, 3, 5},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := New[int](tt.initial)
			s.Grow(tt.grow)
			if got := s.Cap(); got != tt.want {
				t.Errorf("Cap = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestInsertGrows(t *testing.T) {
	var s SlotMap[int]
	keys := make([]Key, 100)
	for i := range keys {
		keys[i] = s.Insert(i)
	}

	if s.Cap() < s.Len() {
		t.Errorf("Cap %d below Len %d", s.Cap(), s.Len())
	}
	for i, k := range keys {
		if got, ok := s.Get(k); !ok || got != i {
			t.Fatalf("Get(keys[%d]) = %d, %v", i, got, ok)
		}
	}
}

func TestVersionRetires(t *testing.T) {
	s := New[int](1)
	k := s.Insert(1)

	k.version = math.MaxUint32 - 2
	s.slots[k.index].version = k.version
	capBefore := s.Cap()

	if _, ok := s.Delete(k); !ok {
		t.Fatal("Delete = false")
	}
	if got := s.Cap(); got != capBefore-1 {
		t.Errorf("Cap = %d, want %d", got, capBefore-1)
	}

	next := s.Insert(2)
	if next.index == k.index {
		t.Error("Insert reused a retired slot")
	}
}
