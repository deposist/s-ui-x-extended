package sub

import (
	"sort"
	"sync"
	"time"

	"github.com/deposist/s-ui-x-extended/database"
	"github.com/deposist/s-ui-x-extended/service"
)

const subscriptionOutputCacheMaxEntries = 4096

var subscriptionOutputCache = newSubscriptionOutputCache(45 * time.Second)

type subscriptionCacheKey struct {
	format subscriptionFormat
	subID  string
}

type subscriptionOutputCacheEntry struct {
	body    string
	headers []string
	expires time.Time
}

type subscriptionOutputCacheStore struct {
	mu       sync.Mutex
	ttl      time.Duration
	entries  map[subscriptionCacheKey]subscriptionOutputCacheEntry
	revision uint64
}

func newSubscriptionOutputCache(ttl time.Duration) *subscriptionOutputCacheStore {
	return &subscriptionOutputCacheStore{ttl: ttl, entries: map[subscriptionCacheKey]subscriptionOutputCacheEntry{}}
}

func init() {
	database.RegisterResetHook("sub.output_cache", func() error {
		clearSubscriptionSettings()
		ClearSubscriptionOutputCache()
		return nil
	})
	service.RegisterSubscriptionCacheInvalidator(ClearSubscriptionOutputCache)
	service.RegisterSubscriptionSettingsInvalidator(clearSubscriptionSettings)
	service.RegisterClientSubscriptionCacheInvalidator(InvalidateClientSubscriptionOutputCache)
}

func clearSubscriptionSettings() {
	clearSubDisplaySettingsCache()
	clearRateLimitSettingCache()
}

func subscriptionCacheGet(key subscriptionCacheKey, now time.Time) (string, []string, bool) {
	subscriptionOutputCache.mu.Lock()
	defer subscriptionOutputCache.mu.Unlock()
	entry, ok := subscriptionOutputCache.entries[key]
	if !ok || !now.Before(entry.expires) {
		delete(subscriptionOutputCache.entries, key)
		return "", nil, false
	}
	return entry.body, append([]string(nil), entry.headers...), true
}

func subscriptionCacheRevision() uint64 {
	subscriptionOutputCache.mu.Lock()
	defer subscriptionOutputCache.mu.Unlock()
	return subscriptionOutputCache.revision
}

func subscriptionCacheSet(key subscriptionCacheKey, body string, headers []string, now time.Time, revision uint64, deadline time.Time) {
	subscriptionOutputCache.mu.Lock()
	defer subscriptionOutputCache.mu.Unlock()
	if revision != subscriptionOutputCache.revision {
		return
	}
	entries := subscriptionOutputCache.entries
	if _, replacing := entries[key]; !replacing && len(entries) >= subscriptionOutputCacheMaxEntries {
		keys := make([]subscriptionCacheKey, 0, len(entries))
		for existing, entry := range entries {
			if !now.Before(entry.expires) {
				delete(entries, existing)
			} else {
				keys = append(keys, existing)
			}
		}
		if len(entries) >= subscriptionOutputCacheMaxEntries {
			sort.Slice(keys, func(i, j int) bool {
				return entries[keys[i]].expires.Before(entries[keys[j]].expires)
			})
			for _, oldest := range keys[:subscriptionOutputCacheMaxEntries/16] {
				delete(entries, oldest)
			}
		}
	}
	expires := now.Add(subscriptionOutputCache.ttl)
	if !deadline.IsZero() && deadline.Before(expires) {
		expires = deadline
	}
	subscriptionOutputCache.entries[key] = subscriptionOutputCacheEntry{
		body:    body,
		headers: append([]string(nil), headers...),
		expires: expires,
	}
}

func ClearSubscriptionOutputCache() {
	subscriptionOutputCache.mu.Lock()
	defer subscriptionOutputCache.mu.Unlock()
	subscriptionOutputCache.entries = map[subscriptionCacheKey]subscriptionOutputCacheEntry{}
	subscriptionOutputCache.revision++
}

func InvalidateClientSubscriptionOutputCache(subIDs []string) {
	if len(subIDs) == 0 {
		// Deletes and legacy clients may not provide a secret in the payload.
		// Fail closed against stale credentials when the affected IDs are unknown.
		ClearSubscriptionOutputCache()
		return
	}
	subscriptionOutputCache.mu.Lock()
	defer subscriptionOutputCache.mu.Unlock()
	subscriptionOutputCache.revision++
	for _, subID := range subIDs {
		for _, format := range [...]subscriptionFormat{formatLink, formatJSON, formatClash} {
			delete(subscriptionOutputCache.entries, subscriptionCacheKey{format, subID})
		}
	}
}
