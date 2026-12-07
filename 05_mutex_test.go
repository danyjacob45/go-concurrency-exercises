package concurrency

import (
	"sync"
	"testing"
	// "time"
)

// =============================================================================
// Tests for Exercise 2.2: sync.Mutex vs sync.RWMutex
// Run with: go test -v -run Test05
// =============================================================================

// --- PART 1: Thread-Safe Counter ---

func TestCounter_Basic(t *testing.T) {
	c := NewCounter()
	if c == nil {
		t.Fatal("NewCounter returned nil")
	}

	if c.Value() != 0 {
		t.Errorf("new counter Value() = %d; want 0", c.Value())
	}

	c.Inc()
	c.Inc()
	c.Inc()
	if c.Value() != 3 {
		t.Errorf("after 3 Inc(), Value() = %d; want 3", c.Value())
	}

	c.Dec()
	if c.Value() != 2 {
		t.Errorf("after Dec(), Value() = %d; want 2", c.Value())
	}
}

func TestCounter_Concurrent(t *testing.T) {
	c := NewCounter()
	if c == nil {
		t.Fatal("NewCounter returned nil")
	}

	var wg sync.WaitGroup
	n := 1000

	// Increment from many goroutines
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c.Inc()
		}()
	}
	wg.Wait()

	if c.Value() != n {
		t.Errorf("after %d concurrent Inc(), Value() = %d; want %d", n, c.Value(), n)
	}
}

// --- PART 2: Thread-Safe Cache ---

func TestCache_Basic(t *testing.T) {
	c := NewCache()
	if c == nil {
		t.Fatal("NewCache returned nil")
	}

	// Empty cache
	if c.Len() != 0 {
		t.Errorf("new cache Len() = %d; want 0", c.Len())
	}

	_, ok := c.Get("key1")
	if ok {
		t.Error("Get on empty cache returned true")
	}

	// Set and Get
	c.Set("key1", "value1")
	v, ok := c.Get("key1")
	if !ok || v != "value1" {
		t.Errorf("Get(key1) = (%q, %v); want (\"value1\", true)", v, ok)
	}

	if c.Len() != 1 {
		t.Errorf("Len() = %d; want 1", c.Len())
	}

	// Delete
	c.Delete("key1")
	_, ok = c.Get("key1")
	if ok {
		t.Error("Get after Delete returned true")
	}

	if c.Len() != 0 {
		t.Errorf("Len() after delete = %d; want 0", c.Len())
	}
}

func TestCache_Concurrent(t *testing.T) {
	c := NewCache()
	if c == nil {
		t.Fatal("NewCache returned nil")
	}

	var wg sync.WaitGroup

	// Concurrent writers
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			key := string(rune('a' + n%26))
			c.Set(key, "value")
		}(i)
	}

	// Concurrent readers
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			key := string(rune('a' + n%26))
			c.Get(key)
		}(i)
	}

	wg.Wait()
	// If no race detector errors, the test passes
}

// --- PART 3: Transfer with Lock Ordering ---

func TestTransfer_Basic(t *testing.T) {
	a1 := NewAccount(1, 100)
	a2 := NewAccount(2, 50)

	ok := Transfer(a1, a2, 30)
	if !ok {
		t.Error("Transfer returned false; want true")
	}

	if a1.Balance() != 70 {
		t.Errorf("account1 balance = %d; want 70", a1.Balance())
	}
	if a2.Balance() != 80 {
		t.Errorf("account2 balance = %d; want 80", a2.Balance())
	}
}

func TestTransfer_InsufficientFunds(t *testing.T) {
	a1 := NewAccount(1, 50)
	a2 := NewAccount(2, 100)

	ok := Transfer(a1, a2, 100)
	if ok {
		t.Error("Transfer with insufficient funds returned true; want false")
	}

	// Balances should be unchanged
	if a1.Balance() != 50 {
		t.Errorf("account1 balance = %d; want 50 (unchanged)", a1.Balance())
	}
	if a2.Balance() != 100 {
		t.Errorf("account2 balance = %d; want 100 (unchanged)", a2.Balance())
	}
}

func TestTransfer_ConcurrentNoDeadlock(t *testing.T) {
	a1 := NewAccount(1, 10000)
	a2 := NewAccount(2, 10000)

	var wg sync.WaitGroup

	// Transfer in both directions concurrently to test for deadlocks
	for i := 0; i < 100; i++ {
		wg.Add(2)
		go func() {
			defer wg.Done()
			Transfer(a1, a2, 1)
		}()
		go func() {
			defer wg.Done()
			Transfer(a2, a1, 1)
		}()
	}

	wg.Wait()

	// Total money should be conserved
	total := a1.Balance() + a2.Balance()
	if total != 20000 {
		t.Errorf("total balance = %d; want 20000 (money conservation violated)", total)
	}
}

// --- PART 4: SafeSlice ---

func TestSafeSlice_Basic(t *testing.T) {
	s := NewSafeSlice()
	if s == nil {
		t.Fatal("NewSafeSlice returned nil")
	}

	if s.Len() != 0 {
		t.Errorf("new SafeSlice Len() = %d; want 0", s.Len())
	}

	s.Append(10)
	s.Append(20)
	s.Append(30)

	if s.Len() != 3 {
		t.Errorf("Len() = %d; want 3", s.Len())
	}

	if v := s.Get(0); v != 10 {
		t.Errorf("Get(0) = %d; want 10", v)
	}
	if v := s.Get(2); v != 30 {
		t.Errorf("Get(2) = %d; want 30", v)
	}
}

func TestSafeSlice_Concurrent(t *testing.T) {
	s := NewSafeSlice()
	if s == nil {
		t.Fatal("NewSafeSlice returned nil")
	}

	var wg sync.WaitGroup
	n := 100

	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(val int) {
			defer wg.Done()
			s.Append(val)
		}(i)
	}

	wg.Wait()

	if s.Len() != n {
		t.Errorf("after %d concurrent Appends, Len() = %d; want %d", n, s.Len(), n)
	}
}

// --- CHALLENGE PROBLEM: ExpiringCache ---

// func TestExpiringCache_Basic(t *testing.T) {
// 	ttl := 50 * time.Millisecond
// 	c := NewExpiringCache(ttl)
// 	if c == nil {
// 		t.Fatal("NewExpiringCache returned nil")
// 	}
//
// 	// 1. Test standard Set and Get
// 	c.Set(1, "Linux")
// 	val, ok := c.Get(1)
// 	if !ok || val != "Linux" {
// 		t.Errorf("Get(1) = (%q, %v); want (\"Linux\", true)", val, ok)
// 	}
//
// 	// 2. Test Lazy Eviction (Wait for expiration)
// 	time.Sleep(100 * time.Millisecond)
// 	_, ok = c.Get(1)
// 	if ok {
// 		t.Error("Get(1) returned true after TTL expired; want false (Lazy Eviction failed)")
// 	}
// }
//
// func TestExpiringCache_CleanExpired(t *testing.T) {
// 	ttl := 50 * time.Millisecond
// 	c := NewExpiringCache(ttl)
//
// 	// Add multiple items
// 	c.Set(1, "A")
// 	c.Set(2, "B")
// 	c.Set(3, "C")
//
// 	// Wait for all to expire
// 	time.Sleep(100 * time.Millisecond)
//
// 	// Trigger bulk cleanup
// 	c.CleanExpired()
//
// 	// Verify items are inaccessible
// 	if _, ok := c.Get(1); ok {
// 		t.Error("Item 1 survived CleanExpired")
// 	}
// 	if _, ok := c.Get(2); ok {
// 		t.Error("Item 2 survived CleanExpired")
// 	}
// }
//
// func TestExpiringCache_Concurrent(t *testing.T) {
// 	ttl := 100 * time.Millisecond
// 	c := NewExpiringCache(ttl)
// 	var wg sync.WaitGroup
//
// 	// Concurrently Set, Get, and Clean to trigger Race Detector if locks are missing
// 	for i := 0; i < 100; i++ {
// 		wg.Add(1)
// 		go func(val int) {
// 			defer wg.Done()
// 			c.Set(val, "Data")
// 			c.Get(val)
// 			if val%10 == 0 { // Occasional bulk clean
// 				c.CleanExpired()
// 			}
// 		}(i)
// 	}
// 	wg.Wait()
// 	// If the Go race detector (-race flag) doesn't panic, this passes.
// }
//
// // --- Conceptual tests ---
//
// // =============================================================================
// // CHALLENGE: Implement a Read-Write cache with expiration
// // =============================================================================
//
// func TestExpiringCache(t *testing.T) {
// 	// Initialize cache with a tiny 50-millisecond TTL
// 	cache := NewExpiringCache(50 * time.Millisecond)
//
// 	// Test 1: Standard Set and Get
// 	cache.Set(1, "system_data")
// 	val, ok := cache.Get(1)
// 	if !ok || val != "system_data" {
// 		t.Errorf("Expected to get 'system_data', got '%v', ok: %v", val, ok)
// 	}
//
// 	// Test 2: Wait for expiration
// 	time.Sleep(100 * time.Millisecond) // Wait longer than TTL
// 	val, ok = cache.Get(1)
// 	if ok {
// 		t.Errorf("Expected entry to be expired (false), but got true with value: %s", val)
// 	}
//
// 	// Test 3: CleanExpired functionality
// 	cache.Set(2, "temp_data")
// 	cache.Set(3, "keep_data") // Set both
//
// 	// Fast forward time by sleeping
// 	time.Sleep(100 * time.Millisecond)
//
// 	// Add a fresh one
// 	cache.Set(4, "fresh_data")
//
// 	// Trigger the cleanup
// 	cache.CleanExpired()
//
// 	// 2 and 3 should be dead, 4 should survive
// 	if _, ok := cache.Get(2); ok {
// 		t.Errorf("Key 2 should have been purged by CleanExpired")
// 	}
// 	if val, ok := cache.Get(4); !ok || val != "fresh_data" {
// 		t.Errorf("Key 4 was fresh and should survive CleanExpired, got: %v", val)
// 	}
// }

func TestMutexConcept_RWMutex(t *testing.T) {
	t.Log("CONCEPT: RWMutex allows multiple concurrent readers OR one exclusive writer")
	t.Log("         Use for read-heavy workloads where reads outnumber writes")
}

func TestExpiringCacheConcept(t *testing.T) {
	t.Log("CONCEPT: Lazy Eviction vs Bulk Cleanup in memory management.")
	t.Log("         Lazy Eviction deletes expired items on the fly during a Get() call, keeping reads fast.")
	t.Log("         CleanExpired() acts as a Garbage Collector, sweeping the map to remove dead items that are never accessed again.")
}
