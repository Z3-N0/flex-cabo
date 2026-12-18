package session

import (
	"context"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

// Inside synctest.Test the clock is fake: time.Sleep returns instantly and
// time.Now advances by exactly the slept duration.

func TestCreateGet(t *testing.T) {
	m := NewManager(time.Hour)
	s := m.Create(42, "name")

	if s.ID == "" || s.UserID != 42 {
		t.Fatalf("Create = %+v", s)
	}
	got, ok := m.Get(s.ID)
	if !ok || got.UserID != 42 {
		t.Fatalf("Get = %+v, %v", got, ok)
	}
	if _, ok := m.Get("unknown"); ok {
		t.Fatal("Get(unknown) found a session")
	}
	if m.Create(42, "name").ID == s.ID {
		t.Fatal("two sessions got the same ID")
	}
}

func TestExpiry(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		m := NewManager(time.Hour)
		s := m.Create(1, "name")

		time.Sleep(59 * time.Minute)
		if _, ok := m.Get(s.ID); !ok {
			t.Fatal("session expired before its TTL")
		}

		// The Get above slid the expiry, so another 59 minutes is still fine.
		time.Sleep(59 * time.Minute)
		if _, ok := m.Get(s.ID); !ok {
			t.Fatal("sliding expiry did not extend the session")
		}

		time.Sleep(time.Hour)
		if _, ok := m.Get(s.ID); ok {
			t.Fatal("session still valid after TTL without use")
		}
		if len(m.sessions) != 0 {
			t.Fatal("expired session was not deleted on Get")
		}
	})
}

func TestDestroy(t *testing.T) {
	m := NewManager(time.Hour)
	s := m.Create(1, "name")
	m.Destroy(s.ID)
	if _, ok := m.Get(s.ID); ok {
		t.Fatal("session survived Destroy")
	}
	m.Destroy("unknown") // must not panic
}

func TestGetReturnsCopy(t *testing.T) {
	m := NewManager(time.Hour)
	s := m.Create(1, "name")

	got, _ := m.Get(s.ID)
	got.UserID = 999

	again, _ := m.Get(s.ID)
	if again.UserID != 1 {
		t.Fatal("changing a returned session changed the stored one")
	}
}

func TestRunDeletesExpired(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		m := NewManager(time.Hour)
		old := m.Create(1, "name")

		ctx, cancel := context.WithCancel(t.Context())
		done := make(chan struct{})
		go func() {
			m.Run(ctx)
			close(done)
		}()

		time.Sleep(50 * time.Minute)
		fresh := m.Create(2, "name") // expires at 1h50m
		time.Sleep(20 * time.Minute)
		synctest.Wait() // let the cleanup goroutine finish its tick

		m.mu.Lock()
		_, oldThere := m.sessions[old.ID]
		_, freshThere := m.sessions[fresh.ID]
		m.mu.Unlock()
		if oldThere {
			t.Error("Run did not delete the expired session")
		}
		if !freshThere {
			t.Error("Run deleted a session that has not expired")
		}

		cancel()
		<-done // Run stops when ctx is cancelled
	})
}

func TestConcurrentUse(t *testing.T) {
	m := NewManager(time.Hour)
	var wg sync.WaitGroup
	for i := range 50 {
		wg.Go(func() {
			s := m.Create(int64(i), "name")
			m.Get(s.ID)
			m.deleteExpired()
			m.Destroy(s.ID)
		})
	}
	wg.Wait() // the race detector (mage test runs -race) flags unsafe access
}
