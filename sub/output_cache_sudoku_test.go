package sub

import (
	"testing"
	"time"
)

func TestSubscriptionOutputCacheHonorsPeerAccessDeadline(t *testing.T) {
	ClearSubscriptionOutputCache()
	t.Cleanup(ClearSubscriptionOutputCache)
	now := time.Now()
	deadline := now.Add(time.Second)
	key := subscriptionCacheKey{formatLink, "peer"}
	subscriptionCacheSet(key, "link", nil, now, subscriptionCacheRevision(), deadline)
	if _, _, ok := subscriptionCacheGet(key, deadline.Add(-time.Nanosecond)); !ok {
		t.Fatal("cache expired before the peer lease")
	}
	if _, _, ok := subscriptionCacheGet(key, deadline); ok {
		t.Fatal("cache retained a link after the peer lease expired")
	}
}

func TestInvalidateClientSubscriptionOutputCacheIsScoped(t *testing.T) {
	ClearSubscriptionOutputCache()
	t.Cleanup(ClearSubscriptionOutputCache)
	now := time.Now()
	revision := subscriptionCacheRevision()
	affected := []subscriptionCacheKey{{formatJSON, "client-a"}, {formatClash, "client-a"}, {formatLink, "client-a"}}
	other := subscriptionCacheKey{formatJSON, "group:client-a"}
	for _, key := range affected {
		subscriptionCacheSet(key, "old", nil, now, revision, time.Time{})
	}
	subscriptionCacheSet(other, "other", nil, now, revision, time.Time{})
	InvalidateClientSubscriptionOutputCache([]string{"client-a"})
	for _, key := range affected {
		// A render started before the change cannot put back the old profile.
		subscriptionCacheSet(key, "late", nil, now, revision, time.Time{})
		if _, _, ok := subscriptionCacheGet(key, now); ok {
			t.Errorf("affected %s subscription survived", key.format)
		}
	}
	if body, _, ok := subscriptionCacheGet(other, now); !ok || body != "other" {
		t.Fatal("a different subscription with a matching suffix was invalidated")
	}
}
