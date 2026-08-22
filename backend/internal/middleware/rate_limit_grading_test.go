package middleware

import (
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func newRateLimitEngine(limiter *RateLimiter) *gin.Engine {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	engine.Use(limiter.Middleware())
	engine.GET("/", func(c *gin.Context) { c.Status(http.StatusOK) })
	return engine
}

func hit(engine *gin.Engine) int {
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	return rec.Code
}

func TestRateLimitWindowReset(t *testing.T) {
	engine := newRateLimitEngine(NewRateLimiter("windowreset001", 2, 200*time.Millisecond))
	if code := hit(engine); code != http.StatusOK {
		t.Fatalf("first request unexpected %d", code)
	}
	if code := hit(engine); code != http.StatusOK {
		t.Fatalf("second request unexpected %d", code)
	}
	if code := hit(engine); code != http.StatusTooManyRequests {
		t.Fatalf("third request should be limited, got %d", code)
	}
	time.Sleep(250 * time.Millisecond)
	if code := hit(engine); code != http.StatusOK {
		t.Fatalf("window did not reset after declared window, got %d", code)
	}
}

func TestRateLimitConcurrentWindow(t *testing.T) {
	engine := newRateLimitEngine(NewRateLimiter("conc001", 1000, time.Minute))
	const workers = 16
	start := make(chan struct{})
	var wg sync.WaitGroup
	codes := make([]int, workers)
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			codes[i] = hit(engine)
		}(i)
	}
	close(start)
	wg.Wait()
	for i, code := range codes {
		if code != http.StatusOK {
			t.Fatalf("worker %d got %d", i, code)
		}
	}
}
