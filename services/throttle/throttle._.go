package throttle

import (
	"context"
	"errors"
	"time"

	"github.com/gofiber/fiber/v3"
	fiberredis "github.com/gofiber/storage/redis/v3"
	goredis "github.com/redis/go-redis/v9"
	"xn--gckvb8fzb.com/glides/services/config"
	"xn--gckvb8fzb.com/hyperuplink/services/redisstorage"
)

const keyPrefix = "throttle:"

var ErrNoRedisClient = errors.New("throttle: storage has no redis client")

type Policy struct {
	Window time.Duration
	Free   int
	Max    time.Duration
}

var (
	SignIn = Policy{Window: 15 * time.Minute, Free: 5, Max: time.Minute}
	OTP    = Policy{Window: 24 * time.Hour, Free: 5, Max: 15 * time.Minute}
)

var attempt = goredis.NewScript(`
local remaining = redis.call('PTTL', KEYS[2])
if remaining > 0 then
	return remaining
end
local n = redis.call('INCR', KEYS[1])
redis.call('PEXPIRE', KEYS[1], ARGV[1])
local free = tonumber(ARGV[2])
if n >= free then
	local shift = n - free
	if shift > 30 then
		shift = 30
	end
	local delay = 1000 * (2 ^ shift)
	local max = tonumber(ARGV[3])
	if delay > max then
		delay = max
	end
	redis.call('SET', KEYS[2], '1', 'PX', math.floor(delay))
end
return 0
`)

var hit = goredis.NewScript(`
local n = redis.call('INCR', KEYS[1])
if n == 1 then
	redis.call('PEXPIRE', KEYS[1], ARGV[1])
end
return n
`)

var uncount = goredis.NewScript(`
local n = tonumber(redis.call('GET', KEYS[1]) or '0')
if n > 0 then
	redis.call('DECR', KEYS[1])
end
return 0
`)

type Throttle struct {
	storage fiber.Storage
	client  goredis.UniversalClient
}

func New(cfg *config.Config) (t *Throttle, err error) {
	t = new(Throttle)

	if t.storage, err = redisstorage.New(cfg); err != nil {
		return nil, err
	}
	rs, ok := t.storage.(*fiberredis.Storage)
	if !ok {
		return nil, ErrNoRedisClient
	}
	t.client = rs.Conn()

	return t, nil
}

func (t *Throttle) Startup() (err error) {
	return nil
}

func (t *Throttle) Shutdown() (err error) {
	return t.storage.Close()
}

func keys(key string) (count string, block string) {
	return keyPrefix + "{" + key + "}:n", keyPrefix + "{" + key + "}:block"
}

func (t *Throttle) Attempt(ctx context.Context, p Policy, key string) (remaining time.Duration, err error) {
	count, block := keys(key)

	ms, err := attempt.Run(ctx, t.client, []string{count, block},
		p.Window.Milliseconds(),
		p.Free,
		p.Max.Milliseconds(),
	).Int64()
	if err != nil {
		return 0, err
	}

	return time.Duration(ms) * time.Millisecond, nil
}

func (t *Throttle) Hit(ctx context.Context, key string, window time.Duration) (n int64, err error) {
	return hit.Run(ctx, t.client, []string{keyPrefix + "{" + key + "}:hits"}, window.Milliseconds()).Int64()
}

func (t *Throttle) Uncount(ctx context.Context, key string) (err error) {
	count, _ := keys(key)
	return uncount.Run(ctx, t.client, []string{count}).Err()
}

func (t *Throttle) Clear(ctx context.Context, key string) (err error) {
	count, block := keys(key)
	return t.client.Del(ctx, count, block).Err()
}

func (t *Throttle) Count(ctx context.Context, key string) (n int64, err error) {
	count, _ := keys(key)
	n, err = t.client.Get(ctx, count).Int64()
	if errors.Is(err, goredis.Nil) {
		return 0, nil
	}
	return n, err
}

func (t *Throttle) Remember(ctx context.Context, key string, ttl time.Duration) (err error) {
	return t.client.Set(ctx, keyPrefix+"known:"+key, "1", ttl).Err()
}

func (t *Throttle) Remembers(ctx context.Context, key string) (known bool, err error) {
	n, err := t.client.Exists(ctx, keyPrefix+"known:"+key).Result()
	return n == 1, err
}

func (t *Throttle) Once(ctx context.Context, key string, ttl time.Duration) (first bool, err error) {
	return t.client.SetNX(ctx, keyPrefix+"once:"+key, "1", ttl).Result()
}
