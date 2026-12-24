package registry

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestCacheTTLDoesNotOverflowDuration(t *testing.T) {
	for _, tc := range []struct {
		name    string
		ttl     int
		age     time.Duration
		expired bool
	}{
		{"ordinary fresh", 24, 12 * time.Hour, false},
		{"ordinary expired", 24, 48 * time.Hour, true},
		{"fraction beyond limit", 1, time.Hour + time.Minute, true},
		{"future", 24, -time.Hour, false},
		{"beyond duration range", 2562048, 12 * time.Hour, false},
		{"much larger TTL", 2147483647, 48 * time.Hour, false},
		{"default fallback", 0, 48 * time.Hour, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			home := t.TempDir()
			t.Setenv("HOME", home)
			t.Setenv("XDG_CACHE_HOME", home)
			if err := os.WriteFile(filepath.Join(home, ".skrc"), []byte(fmt.Sprintf(`{"registry_ttl_hours":%d}`, tc.ttl)), 0600); err != nil {
				t.Fatal(err)
			}
			if got := cacheExpired(time.Now().Add(-tc.age)); got != tc.expired {
				t.Errorf("cacheExpired=%v, want %v", got, tc.expired)
			}
			if err := saveRegistryCache(&Registry{Version: "fixture"}); err != nil {
				t.Fatal(err)
			}
			if err := saveSearchIndexCache(&SearchIndex{Version: "fixture"}); err != nil {
				t.Fatal(err)
			}
			modified := time.Now().Add(-tc.age)
			for _, p := range []string{configRegistryCachePathForTest(t), configSearchIndexCachePathForTest(t)} {
				if err := os.Chtimes(p, modified, modified); err != nil {
					t.Fatal(err)
				}
			}
			_, rerr := loadRegistryCache()
			_, serr := loadSearchIndexCache()
			if got := rerr != nil; got != tc.expired {
				t.Errorf("registry cache expired=%v, want %v: %v", got, tc.expired, rerr)
			}
			if got := serr != nil; got != tc.expired {
				t.Errorf("search cache expired=%v, want %v: %v", got, tc.expired, serr)
			}
		})
	}
}

// time.Duration saturates at roughly 292 years, but cache timestamps and
// hour-valued TTLs can span a longer range.
func TestCacheTTLForOldTimestamps(t *testing.T) {
	for _, tc := range []struct {
		ttl     int
		expired bool
	}{
		{3000000, true},
		{4000000, false},
	} {
		t.Run(fmt.Sprint(tc.ttl), func(t *testing.T) {
			home := t.TempDir()
			t.Setenv("HOME", home)
			if err := os.WriteFile(filepath.Join(home, ".skrc"), []byte(fmt.Sprintf(`{"registry_ttl_hours":%d}`, tc.ttl)), 0600); err != nil {
				t.Fatal(err)
			}
			// 400 years, avoiding dependency on the calendar date of the test run.
			old := time.Now().AddDate(-400, 0, 0)
			if got := cacheExpired(old); got != tc.expired {
				t.Errorf("cacheExpired=%v, want %v", got, tc.expired)
			}
		})
	}
}
