package cache

import (
	"context"
	"fmt"
	"log/slog"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestInMemory_Get(t *testing.T) {
	ctx := context.Background()
	key := "key"
	value := "value"
	l := slog.Default()

	t.Run("ok---return value", func(t *testing.T) {
		c, err := NewInMemory[string, any](l)
		require.NoError(t, err)
		defer c.Close()

		require.True(t, c.Set(ctx, key, value, 1*time.Minute))

		got, ok := c.Get(ctx, key)
		require.True(t, ok)
		assert.Equal(t, value, got)
	})

	t.Run("fail---missing key: return zero", func(t *testing.T) {
		c, err := NewInMemory[string, any](l)
		require.NoError(t, err)
		defer c.Close()

		require.True(t, c.Set(ctx, "wrong_key", value, 1*time.Minute))
		_, ok := c.Get(ctx, key)
		require.False(t, ok)
	})

	t.Run("fail---key is expired: return zero", func(t *testing.T) {
		c, err := NewInMemory[string, any](l)
		require.NoError(t, err)
		defer c.Close()

		require.True(t, c.Set(ctx, key, value, time.Millisecond))
		time.Sleep(5 * time.Millisecond)
		_, ok := c.Get(ctx, key)
		require.False(t, ok)
	})

	t.Run("fail---ttl is lower than zero: return false", func(t *testing.T) {
		c, err := NewInMemory[string, any](l)
		require.NoError(t, err)
		defer c.Close()

		require.False(t, c.Set(ctx, key, value, -2*time.Millisecond))
	})
}

func TestInMemory_Has(t *testing.T) {
	ctx := context.Background()
	l := slog.Default()

	c, err := NewInMemory[string, any](l)
	require.NoError(t, err)
	defer c.Close()

	assert.False(t, c.Has(ctx, "key"))

	require.True(t, c.Set(ctx, "key", "value", time.Minute))
	assert.True(t, c.Has(ctx, "key"))

	require.True(t, c.Set(ctx, "expired", "value", time.Millisecond))
	time.Sleep(5 * time.Millisecond)
	assert.False(t, c.Has(ctx, "expired"))
}

func TestInMemory_Set(t *testing.T) {
	ctx := context.Background()
	key := "key"
	value := "value"
	l := slog.Default()

	t.Run("ok---store value", func(t *testing.T) {
		c, err := NewInMemory[string, any](l)
		require.NoError(t, err)
		defer c.Close()

		require.True(t, c.Set(ctx, key, value, time.Minute))

		got, ok := c.Get(ctx, key)
		require.True(t, ok)
		assert.Equal(t, value, got)
	})

	t.Run("ok---overwrite existing value", func(t *testing.T) {
		c, err := NewInMemory[string, any](l)
		require.NoError(t, err)
		defer c.Close()

		require.True(t, c.Set(ctx, key, "old", time.Minute))
		require.True(t, c.Set(ctx, key, "new", time.Minute))

		got, ok := c.Get(ctx, key)
		require.True(t, ok)
		assert.Equal(t, "new", got)
	})

	t.Run("fail---ttl is zero: return false", func(t *testing.T) {
		c, err := NewInMemory[string, any](l)
		require.NoError(t, err)
		defer c.Close()

		require.False(t, c.Set(ctx, key, value, 0))

		_, ok := c.Get(ctx, key)
		assert.False(t, ok)
	})

	t.Run("fail---ttl is negative: return false", func(t *testing.T) {
		c, err := NewInMemory[string, any](l)
		require.NoError(t, err)
		defer c.Close()

		require.False(t, c.Set(ctx, key, value, -time.Millisecond))

		_, ok := c.Get(ctx, key)
		assert.False(t, ok)
	})
}

func TestInMemory_Delete(t *testing.T) {
	ctx := context.Background()
	key := "key"
	value := "value"

	t.Run("ok---delete existing key", func(t *testing.T) {
		c, err := NewInMemory[string, any](slog.Default())
		require.NoError(t, err)
		defer c.Close()

		require.True(t, c.Set(ctx, key, value, time.Minute))
		require.True(t, c.Delete(ctx, key))

		_, ok := c.Get(ctx, key)
		assert.False(t, ok)
	})

	t.Run("ok---delete missing key returns true", func(t *testing.T) {
		c, err := NewInMemory[string, any](slog.Default())
		require.NoError(t, err)
		defer c.Close()

		// Текущее поведение: Delete несуществующего ключа → true.
		assert.True(t, c.Delete(ctx, "missing"))
	})

	t.Run("ok---delete does not affect other keys", func(t *testing.T) {
		c, err := NewInMemory[string, any](slog.Default())
		require.NoError(t, err)
		defer c.Close()

		require.True(t, c.Set(ctx, "a", 1, time.Minute))
		require.True(t, c.Set(ctx, "b", 2, time.Minute))

		require.True(t, c.Delete(ctx, "a"))

		_, ok := c.Get(ctx, "a")
		assert.False(t, ok)

		got, ok := c.Get(ctx, "b")
		require.True(t, ok)
		assert.Equal(t, 2, got)
	})

	t.Run("ok---double delete without panic", func(t *testing.T) {
		c, err := NewInMemory[string, any](slog.Default())
		require.NoError(t, err)
		defer c.Close()

		require.True(t, c.Set(ctx, key, value, time.Minute))
		require.True(t, c.Delete(ctx, key))
		require.NotPanics(t, func() {
			c.Delete(ctx, key)
		})
	})

	t.Run("ok---has returns false after delete", func(t *testing.T) {
		c, err := NewInMemory[string, any](slog.Default())
		require.NoError(t, err)
		defer c.Close()

		require.True(t, c.Set(ctx, key, value, time.Minute))
		require.True(t, c.Has(ctx, key))

		require.True(t, c.Delete(ctx, key))
		assert.False(t, c.Has(ctx, key))
	})
}

func TestInMemory_Flush(t *testing.T) {
	ctx := context.Background()

	t.Run("ok---flush removes all keys", func(t *testing.T) {
		c, err := NewInMemory[string, any](slog.Default())
		require.NoError(t, err)
		defer c.Close()

		require.True(t, c.Set(ctx, "a", 1, time.Minute))
		require.True(t, c.Set(ctx, "b", 2, time.Minute))
		require.True(t, c.Set(ctx, "c", 3, time.Minute))

		c.Flush()

		for _, k := range []string{"a", "b", "c"} {
			_, ok := c.Get(ctx, k)
			assert.False(t, ok, "key %q must be removed", k)
		}
	})

	t.Run("ok---flush on empty cache does not panic", func(t *testing.T) {
		c, err := NewInMemory[string, any](slog.Default())
		require.NoError(t, err)
		defer c.Close()

		require.NotPanics(t, func() { c.Flush() })
	})

	t.Run("ok---cache is usable after flush", func(t *testing.T) {
		c, err := NewInMemory[string, any](slog.Default())
		require.NoError(t, err)
		defer c.Close()

		require.True(t, c.Set(ctx, "a", 1, time.Minute))
		c.Flush()

		// После Flush можно снова писать и читать.
		require.True(t, c.Set(ctx, "b", 2, time.Minute))

		got, ok := c.Get(ctx, "b")
		require.True(t, ok)
		assert.Equal(t, 2, got)

		// Старый ключ не вернулся.
		_, ok = c.Get(ctx, "a")
		assert.False(t, ok)
	})

	t.Run("ok---double flush without panic", func(t *testing.T) {
		c, err := NewInMemory[string, any](slog.Default())
		require.NoError(t, err)
		defer c.Close()

		require.True(t, c.Set(ctx, "a", 1, time.Minute))

		require.NotPanics(t, func() {
			c.Flush()
			c.Flush()
		})
	})
}

func TestInMemory_Close(t *testing.T) {
	l := slog.Default()

	t.Run("ok---close without panic", func(t *testing.T) {
		c, err := NewInMemory[string, any](l)
		require.NoError(t, err)

		require.NotPanics(t, func() { c.Close() })
	})

	t.Run("ok---double close without panic", func(t *testing.T) {
		c, err := NewInMemory[string, any](l)
		require.NoError(t, err)
		defer c.Close() // страховка

		c.Close()

		require.NotPanics(t, func() { c.Close() })
	})
}

func TestInMemory_expiredKeys(t *testing.T) {
	ctx := context.Background()
	l := slog.Default()

	t.Run("ok---added expired keys", func(t *testing.T) {
		c := &InMemory[string, any]{
			data:        make(map[string]entry[any]),
			expiredKeys: make(chan string, expiredKeysSize),
			done:        make(chan struct{}),
			logger:      l,
		}

		keys := []string{"key1", "key2", "key3"}
		past := time.Now().Add(-time.Second)
		for _, k := range keys {
			c.data[k] = entry[any]{value: "v", expiresAt: past}
		}

		for _, k := range keys {
			_, ok := c.Get(ctx, k)
			require.False(t, ok)
		}

		// Собираем всё, что пришло, без блокировки.
		var got []string
		for {
			select {
			case k := <-c.expiredKeys:
				got = append(got, k)
				continue
			default:
			}
			break
		}

		fmt.Printf("%s: %v", "KEYS", got)
		fmt.Println()
		assert.ElementsMatch(t, keys, got)
	})
}

// Проверка фоновой очистки одного ключа
func TestInMemory_Cleaner_RemovesExpiredKey(t *testing.T) {
	ctx := context.Background()

	c, err := NewInMemory[string, any](slog.Default())
	require.NoError(t, err)
	defer c.Close()

	require.True(t, c.Set(ctx, "key", "value", time.Millisecond))
	time.Sleep(5 * time.Millisecond)

	// Get триггерит отправку в expiredKeys.
	_, ok := c.Get(ctx, "key")
	require.False(t, ok)

	// Ждём, пока cleaner удалит запись из data.
	require.Eventually(t, func() bool {
		c.rwmu.RLock()
		defer c.rwmu.RUnlock()
		_, exists := c.data["key"]
		return !exists
	}, time.Second, time.Millisecond)
}

// Проверка фоновой очистки нескольких ключей
func TestInMemory_Cleaner_RemovesMultipleExpiredKeys(t *testing.T) {
	ctx := context.Background()

	c, err := NewInMemory[string, any](slog.Default())
	require.NoError(t, err)
	defer c.Close()

	keys := []string{"key1", "key2", "key3"}
	for _, k := range keys {
		require.True(t, c.Set(ctx, k, "value", time.Millisecond))
	}
	time.Sleep(5 * time.Millisecond)

	// Триггерим отправку в expiredKeys.
	for _, k := range keys {
		_, ok := c.Get(ctx, k)
		require.False(t, ok)
	}

	require.Eventually(t, func() bool {
		c.rwmu.RLock()
		defer c.rwmu.RUnlock()
		for _, k := range keys {
			if _, exists := c.data[k]; exists {
				return false
			}
		}
		return true
	}, time.Second, time.Millisecond)
}
