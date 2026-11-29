package middlewares

import (
	"strconv"
	"sync"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/limiter"

	"satuara_be/domain/errx"
)

// DeviceLimit membuat rate limiter per DEVICE KEY (bukan per IP). Pasang setelah Device.
//
// Alasan: FE memanggil API lewat proxy Next.js, jadi semua request datang dari IP server FE; mahasiswa
// di WiFi kampus juga berbagi IP. Limiter per IP akan membuat semua orang berbagi jatah lalu error 429.
// Dengan device key, setiap perangkat punya jatah sendiri.
//
// Saat terlampaui: 429 {"error":{"code":"rate_limited",...}} + header Retry-After (diisi limiter Fiber).
func DeviceLimit(maxReq int, window time.Duration) fiber.Handler {
	return limiter.New(limiter.Config{
		Max:        maxReq,
		Expiration: window,
		KeyGenerator: func(c fiber.Ctx) string {
			if id := DeviceFrom(c).ID; id != "" {
				return id
			}
			return "ip:" + c.IP() // cadangan; seharusnya tidak terjadi karena Device selalu dipasang lebih dulu
		},
		LimitReached: func(c fiber.Ctx) error {
			retry, _ := strconv.Atoi(c.GetRespHeader(fiber.HeaderRetryAfter))
			return rateLimitedError(retry)
		},
	})
}

// tooManyRequests membalas 429 dengan header Retry-After.
func tooManyRequests(c fiber.Ctx, retry time.Duration) error {
	secs := max(1, int(retry.Round(time.Second).Seconds()))
	c.Set(fiber.HeaderRetryAfter, strconv.Itoa(secs))
	return rateLimitedError(secs)
}

func rateLimitedError(secs int) error {
	if secs <= 0 {
		return errx.ErrRateLimited
	}
	return errx.ErrRateLimited.WithMessage("Terlalu banyak permintaan. Coba lagi dalam " + strconv.Itoa(secs) + " detik.")
}

// WindowCounter adalah penghitung fixed-window sederhana per kunci (mis. IP), aman untuk goroutine.
// Seluruh map dikosongkan setiap jendela baru, jadi memori tidak tumbuh tanpa batas.
type WindowCounter struct {
	mu     sync.Mutex
	max    int
	window time.Duration
	start  time.Time
	counts map[string]int
	now    func() time.Time
}

// NewWindowCounter membuat penghitung dengan batas maxReq per window.
func NewWindowCounter(maxReq int, window time.Duration) *WindowCounter {
	return &WindowCounter{max: maxReq, window: window, counts: map[string]int{}, now: time.Now}
}

// Allow mencatat satu kejadian untuk key. allowed=false bila sudah melewati batas; retry = sisa waktu jendela.
func (w *WindowCounter) Allow(key string) (allowed bool, retry time.Duration) {
	w.mu.Lock()
	defer w.mu.Unlock()
	now := w.now()
	if now.Sub(w.start) >= w.window {
		w.start = now
		clear(w.counts)
	}
	if w.counts[key] >= w.max {
		return false, w.window - now.Sub(w.start)
	}
	w.counts[key]++
	return true, 0
}
