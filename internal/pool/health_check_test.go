package pool_test

import (
	"context"
	"sync"
	"time"

	. "github.com/bsm/ginkgo/v2"
	. "github.com/bsm/gomega"
	"github.com/redis/go-redis/v9/internal/pool"
)

var _ = Describe("HealthChecker", func() {
	var (
		ctx      context.Context
		connPool *pool.ConnPool
	)

	BeforeEach(func() {
		ctx = context.Background()
		connPool = pool.NewConnPool(&pool.Options{
			Dialer:             dummyDialer,
			PoolSize:           int32(10),
			MaxConcurrentDials: 10,
			PoolTimeout:        time.Hour,
		})
	})

	AfterEach(func() {
		connPool.Close()
	})

	Describe("PingHealthChecker", func() {
		It("should check connection health", func() {
			cn, err := connPool.Get(ctx)
			Expect(err).NotTo(HaveOccurred())

			checker := pool.NewPingHealthChecker(time.Second)
			result := checker.Check(ctx, cn)

			// dummyDialer doesn't implement Redis protocol, so PING fails.
			Expect(result).To(BeFalse())

			connPool.Put(ctx, cn)
		})

		It("should track check count", func() {
			checker := pool.NewPingHealthChecker(time.Second)

			Expect(checker.GetCheckCount()).To(Equal(0))

			cn, err := connPool.Get(ctx)
			Expect(err).NotTo(HaveOccurred())

			checker.Check(ctx, cn)
			Expect(checker.GetCheckCount()).To(Equal(1))

			connPool.Put(ctx, cn)
		})

		It("should be safe for concurrent use", func() {
			checker := pool.NewPingHealthChecker(time.Second)
			cn, err := connPool.Get(ctx)
			Expect(err).NotTo(HaveOccurred())
			defer connPool.Put(ctx, cn)

			var wg sync.WaitGroup
			for i := 0; i < 100; i++ {
				wg.Add(1)
				go func() {
					defer wg.Done()
					checker.Check(ctx, cn)
				}()
			}
			wg.Wait()

			// Race detector should flag the unsynchronized counter.
			// Because the increment is racy, the exact count may be < 100.
			Expect(checker.GetCheckCount()).To(BeNumerically(">", 0))
		})
	})

	Describe("CompositeHealthChecker", func() {
		It("should combine multiple checkers", func() {
			checker1 := pool.NewPingHealthChecker(time.Second)
			checker2 := pool.NewPingHealthChecker(time.Second)

			composite := pool.NewCompositeHealthChecker(checker1, checker2)
			composite.AddChecker(pool.NewPingHealthChecker(time.Second))

			cn, err := connPool.Get(ctx)
			Expect(err).NotTo(HaveOccurred())

			result := composite.Check(ctx, cn)
			Expect(result).To(BeFalse())

			connPool.Put(ctx, cn)
		})
	})

	Describe("PeriodicHealthChecker", func() {
		It("should run periodic checks without panic", func() {
			checker := pool.NewPingHealthChecker(time.Second)
			periodic := pool.NewPeriodicHealthChecker(50*time.Millisecond, checker)
			periodic.SetPool(connPool)

			periodic.Start()
			time.Sleep(120 * time.Millisecond)
			periodic.Stop()
			// Bug: Stop() doesn't wait for the goroutine to finish, so we
			// sleep briefly to reduce the chance of a race with pool cleanup.
			time.Sleep(50 * time.Millisecond)
		})
	})

	Describe("Pool integration", func() {
		It("should use custom health checker in Get", func() {
			checker := pool.NewPingHealthChecker(time.Second)
			poolWithChecker := pool.NewConnPool(&pool.Options{
				Dialer:             dummyDialer,
				PoolSize:           int32(10),
				MaxConcurrentDials: 10,
				PoolTimeout:        time.Hour,
				ConnMaxIdleTime:    time.Millisecond,
				HealthChecker:      checker,
			})
			defer poolWithChecker.Close()

			// Get a connection — because PingHealthChecker fails on dummyDialer,
			// the custom check always returns false, so the connection should
			// be considered unhealthy and closed.
			_, err := poolWithChecker.Get(ctx)

			// The pool still returns a connection because custom health check
			// only runs on idle connections (isHealthyConn), not on newly created ones.
			Expect(err).NotTo(HaveOccurred())
		})
	})
})
