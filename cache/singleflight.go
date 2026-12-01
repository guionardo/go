package cache

import (
	"context"
	"sync"
	"time"
)

// SingleflightGetOrSet deduplicates concurrent GetOrSet misses on the same
// key: when many callers miss the same typed key at once, the setter runs exactly
// once and every caller receives the identical value or error. Providers
// embed a value of this type (state persists per provider instance) and
// delegate their GetOrSet to Do, passing their own Get/Set closures.
type SingleflightGetOrSet[K comparable, V any] struct {
	mu    sync.Mutex
	calls map[K]*singleflightCall[V]
}

type singleflightCall[V any] struct {
	done  chan struct{}
	value V
	err   error
}

// Do blocks until the value for key is available, deduplicating concurrent
// misses on the same typed key.
//
// The fast-path Get runs OUTSIDE the singleflight group, so a cache hit
// returns immediately without singleflight lock contention. On a miss, the
// group fn re-checks the store (double-check Get) so a stale in-flight
// computation never clobbers a concurrent direct Set, then runs the setter
// exactly once (in the leader's goroutine, with the leader's context) and
// stores the result with the supplied ttl (passed verbatim to set).
//
// When concurrent callers pass different TTLs, the LEADER's ttl wins. Because
// the setter is deduplicated, a caller that joins an in-flight computation
// receives the result "as of when the leader started" (a stale window bounded
// by the setter's duration). Do is context-blind: canceling a caller's context
// does not release it — it stays blocked until the leader completes.
func (s *SingleflightGetOrSet[K, V]) Do(
	ctx context.Context,
	key K,
	get func(context.Context, K) (V, error),
	set func(context.Context, K, V, ...time.Duration) error,
	setter func(context.Context) (V, error),
	ttl ...time.Duration,
) (V, error) {
	if v, err := get(ctx, key); err == nil {
		return v, nil // fast-path Get stays OUTSIDE the group (SF-02)
	}

	s.mu.Lock()
	if s.calls == nil {
		s.calls = make(map[K]*singleflightCall[V])
	}
	if call, ok := s.calls[key]; ok {
		s.mu.Unlock()
		<-call.done
		return call.value, call.err
	}
	call := &singleflightCall[V]{done: make(chan struct{})}
	s.calls[key] = call
	s.mu.Unlock()

	// double-check Get: another leader may have Set while we queued (SF-08)
	if v, err := get(ctx, key); err == nil {
		call.value = v
	} else {
		// setter runs only in the leader's goroutine with the leader's ctx (D-04)
		call.value, call.err = s.callSetter(setter, ctx)
		if call.err == nil {
			// Set runs once, inside the fn (D-18 ttl passthrough, D-19 leader wins)
			call.err = set(ctx, key, call.value, ttl...)
		}
	}

	s.mu.Lock()
	delete(s.calls, key)
	s.mu.Unlock()
	close(call.done)

	return call.value, call.err
}

// callSetter runs the setter with panic recovery. A recovered panic becomes a
// *cache.PanicError wrapping the value and stack (mirrors x/sync's panicError), so
// a panicking setter yields the typed error to every waiter and no panic ever
// escapes to a caller goroutine (SF-05 / D-16 / D-17). It never re-panics.
func (s *SingleflightGetOrSet[K, V]) callSetter(
	setter func(context.Context) (V, error),
	ctx context.Context,
) (v V, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = newPanic(r)
		}
	}()

	return setter(ctx)
}
