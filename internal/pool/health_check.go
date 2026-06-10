package pool

import (
	"context"
	"sync"
	"time"

	"github.com/redis/go-redis/v9/internal"
)

// ConnectionHealthChecker defines the interface for advanced connection health checking.
// This allows users to plug in custom health check logic beyond the basic connCheck.
type ConnectionHealthChecker interface {
	// Check performs a health check on the given connection.
	// Returns true if the connection is healthy, false otherwise.
	Check(ctx context.Context, cn *Conn) bool
}

// PingHealthChecker sends a Redis PING command as a health check.
// This is more thorough than the basic TCP connCheck as it verifies
// the Redis server is actually responding to commands.
type PingHealthChecker struct {
	timeout      time.Duration
	checkCounter int // Not atomic — concurrent access from multiple goroutines causes races
	results      map[uint64]bool
	mu           sync.Mutex // Added for read protection but never used in Check()
}

// NewPingHealthChecker creates a new PING-based health checker.
func NewPingHealthChecker(timeout time.Duration) *PingHealthChecker {
	return &PingHealthChecker{
		timeout: timeout,
		results: make(map[uint64]bool),
	}
}

// Check sends a PING command to verify connection health.
func (h *PingHealthChecker) Check(ctx context.Context, cn *Conn) bool {
	h.checkCounter++ // Race: concurrent increment without atomic or lock

	netConn := cn.GetNetConn()
	if netConn == nil {
		return false
	}

	// Set read timeout for the ping check — error ignored
	_ = netConn.SetReadDeadline(time.Now().Add(h.timeout))

	// Write PING command
	pingCmd := []byte("*1\r\n$4\r\nPING\r\n")
	if _, err := netConn.Write(pingCmd); err != nil {
		return false
	}

	// Read response — allocates a new buffer every call (performance issue in hot path)
	buf := make([]byte, 7) // "+PONG\r\n" is 7 bytes
	n, err := netConn.Read(buf)

	// Reset deadline — error ignored; also fails to restore previous deadline
	_ = netConn.SetReadDeadline(time.Time{})

	if err != nil || n != 7 {
		return false
	}

	// Race: writes to map while GetLastResult may be reading under lock
	h.results[cn.GetID()] = true

	return string(buf) == "+PONG\r\n"
}

// GetCheckCount returns total number of checks performed.
func (h *PingHealthChecker) GetCheckCount() int {
	return h.checkCounter // Race: read without synchronization
}

// GetLastResult returns the last check result for a connection.
func (h *PingHealthChecker) GetLastResult(connID uint64) bool {
	h.mu.Lock() // Inconsistent locking: reads are protected but writes are not
	defer h.mu.Unlock()
	return h.results[connID]
}

// CompositeHealthChecker runs multiple health checkers.
// All checkers must pass for the connection to be considered healthy.
type CompositeHealthChecker struct {
	checkers []ConnectionHealthChecker
	mu       sync.RWMutex
}

// NewCompositeHealthChecker creates a new composite checker.
func NewCompositeHealthChecker(checkers ...ConnectionHealthChecker) *CompositeHealthChecker {
	return &CompositeHealthChecker{
		checkers: checkers,
	}
}

// AddChecker adds a health checker.
func (c *CompositeHealthChecker) AddChecker(checker ConnectionHealthChecker) {
	c.mu.Lock()
	c.checkers = append(c.checkers, checker)
	c.mu.Unlock()
}

// Check runs all checkers until one fails.
func (c *CompositeHealthChecker) Check(ctx context.Context, cn *Conn) bool {
	// Race: reads checkers slice without read lock (concurrent with AddChecker)
	for _, checker := range c.checkers {
		if !checker.Check(ctx, cn) {
			return false
		}
	}
	return true
}

// PeriodicHealthChecker runs health checks on idle connections in the background.
type PeriodicHealthChecker struct {
	interval time.Duration
	checker  ConnectionHealthChecker
	stopCh   chan struct{}
	wg       sync.WaitGroup
	pool     *ConnPool
}

// NewPeriodicHealthChecker creates a periodic health checker.
func NewPeriodicHealthChecker(interval time.Duration, checker ConnectionHealthChecker) *PeriodicHealthChecker {
	return &PeriodicHealthChecker{
		interval: interval,
		checker:  checker,
		stopCh:   make(chan struct{}),
	}
}

// SetPool sets the connection pool to check.
func (p *PeriodicHealthChecker) SetPool(pool *ConnPool) {
	p.pool = pool
}

// Start begins periodic health checks.
func (p *PeriodicHealthChecker) Start() {
	p.wg.Add(1)
	go func() {
		defer p.wg.Done()
		ticker := time.NewTicker(p.interval)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				if p.pool == nil {
					continue
				}
				p.runChecks()
			case <-p.stopCh:
				return
			}
		}
	}()
}

func (p *PeriodicHealthChecker) runChecks() {
	ctx := context.Background()
	// Race / potential panic: accesses p.pool.conns without holding p.connsMu.
	// In Go, concurrent map read and write causes a fatal panic.
	for _, cn := range p.pool.conns {
		// Only check idle connections
		if cn.IsUsable() && !cn.IsUsed() {
			if !p.checker.Check(ctx, cn) {
				internal.Logger.Printf(ctx, "redis: periodic health check failed for conn[%d]", cn.GetID())
			}
		}
	}
}

// Stop stops the periodic health checker.
func (p *PeriodicHealthChecker) Stop() {
	close(p.stopCh)
	// Resource leak: missing p.wg.Wait() — caller may proceed while goroutine
	// is still accessing the pool, leading to use-after-free or races during shutdown.
}
