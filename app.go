package main

import (
	"context"
	"fmt"
	"sync"
	"time"

	"scoop-x/internal/cache"
	"scoop-x/internal/config"
	"scoop-x/internal/history"
	"scoop-x/internal/scoop"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// cacheEntry stores cached data with expiration
type cacheEntry struct {
	data      interface{}
	timestamp time.Time
}

// App struct
type App struct {
	ctx       context.Context
	scoop     *scoop.Client
	history   *history.Store
	config    *config.Manager
	cache     map[string]cacheEntry
	diskCache *cache.DiskCache
	mu        sync.RWMutex
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{
		cache: make(map[string]cacheEntry),
	}
}

// getCache returns cached data if it exists and is not expired
func (a *App) getCache(key string, maxAge time.Duration) (interface{}, bool) {
	a.mu.RLock()
	defer a.mu.RUnlock()
	if entry, ok := a.cache[key]; ok {
		if time.Since(entry.timestamp) < maxAge {
			return entry.data, true
		}
	}
	return nil, false
}

// getCacheOrDiskOrFetch returns cached data from memory, or falls back to disk cache, or fetches fresh
func getCacheOrDiskOrFetch[T any](a *App, memKey string, diskKey string, maxAge time.Duration, fetch func() ([]T, error)) ([]T, error) {
	// 1. Try memory cache (fast path)
	if cached, ok := a.getCache(memKey, maxAge); ok {
		if result, ok := cached.([]T); ok {
			return result, nil
		}
	}

	// 2. Try disk cache (stale but usable)
	if a.diskCache != nil {
		var data []T
		if _, ok := a.diskCache.Load(diskKey, &data); ok {
			a.setCache(memKey, data)
			return data, nil
		}
	}

	// 3. Fetch fresh from scoop
	result, err := fetch()
	if err != nil {
		return nil, err
	}
	a.setCacheAndDisk(memKey, diskKey, result)
	return result, nil
}

// setCache stores data in memory cache
func (a *App) setCache(key string, data interface{}) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.cache[key] = cacheEntry{
		data:      data,
		timestamp: time.Now(),
	}
}

// setCacheAndDisk stores data in both memory and disk cache
func (a *App) setCacheAndDisk(key string, diskKey string, data interface{}) {
	a.setCache(key, data)
	if a.diskCache != nil {
		a.diskCache.Save(diskKey, data)
	}
}

// startup is called when the app starts
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx

	// Initialize config manager first (needed for proxy)
	mgr, err := config.NewManager()
	if err == nil {
		a.config = mgr
	}

	// Initialize disk cache
	dc, err := cache.NewDiskCache()
	if err == nil {
		a.diskCache = dc
	}

	// Initialize scoop client
	client, err := scoop.NewClient()
	if err == nil {
		// Apply proxy from config
		if a.config != nil && a.config.Config.Proxy != "" {
			client.SetProxy(a.config.Config.Proxy)
		}
		a.scoop = client
	}

	// Initialize history store
	store, err := history.NewStore()
	if err == nil {
		a.history = store
	}

	// Pre-load disk cache into memory for fast first paint
	a.preloadDiskCache()
}

// preloadDiskCache loads cached data from disk into memory on startup.
// Uses time.Now() as timestamp so the memory cache treats it as "fresh enough"
// for the first render, while the background RefreshAll will update with truly fresh data.
func (a *App) preloadDiskCache() {
	if a.diskCache == nil {
		return
	}

	a.mu.Lock()
	defer a.mu.Unlock()

	// Load installed packages
	var installed []scoop.InstalledPackage
	if _, ok := a.diskCache.Load("installed", &installed); ok {
		a.cache["installed"] = cacheEntry{data: installed, timestamp: time.Now()}
	}

	// Load buckets
	var buckets []scoop.Bucket
	if _, ok := a.diskCache.Load("buckets", &buckets); ok {
		a.cache["buckets"] = cacheEntry{data: buckets, timestamp: time.Now()}
	}

	// Load updatable packages
	var updatable []scoop.InstalledPackage
	if _, ok := a.diskCache.Load("updatable", &updatable); ok {
		a.cache["updatable"] = cacheEntry{data: updatable, timestamp: time.Now()}
	}
}

// ==================== System ====================

// CheckScoopInstalled checks if Scoop is installed
func (a *App) CheckScoopInstalled() (bool, error) {
	if a.scoop == nil {
		return false, fmt.Errorf("scoop client not initialized")
	}
	installed, _, err := a.scoop.CheckInstalled()
	return installed, err
}

// GetScoopVersion returns the Scoop version string
func (a *App) GetScoopVersion() (string, error) {
	if a.scoop == nil {
		return "", fmt.Errorf("scoop client not initialized")
	}
	_, version, err := a.scoop.CheckInstalled()
	if err != nil {
		return "", err
	}
	return version, nil
}

// ListBucketPackages returns all packages in a specific bucket (or all buckets if bucket is empty)
func (a *App) ListBucketPackages(bucket string) ([]scoop.SearchResult, error) {
	if a.scoop == nil {
		return nil, fmt.Errorf("scoop not installed")
	}
	return a.scoop.ListBucketPackages(bucket)
}

// ==================== Dashboard ====================

// DashboardStats represents dashboard statistics
type DashboardStats struct {
	InstalledCount int             `json:"installedCount"`
	UpdatableCount int             `json:"updatableCount"`
	BucketCount    int             `json:"bucketCount"`
	RecentActions  []history.Entry `json:"recentActions"`
}

// GetDashboardStats returns dashboard statistics
func (a *App) GetDashboardStats() (*DashboardStats, error) {
	stats := &DashboardStats{}

	if a.scoop != nil {
		installed, _ := a.scoop.GetInstalledPackages()
		stats.InstalledCount = len(installed)

		updatable, _ := a.scoop.GetUpdatablePackages()
		stats.UpdatableCount = len(updatable)

		buckets, _ := a.scoop.ListBuckets()
		stats.BucketCount = len(buckets)
	}

	if a.history != nil {
		stats.RecentActions = a.history.GetRecentEntries(5)
	}

	return stats, nil
}

// ==================== Package Management ====================

// SearchPackages searches for packages
func (a *App) SearchPackages(keyword string) ([]scoop.SearchResult, error) {
	if a.scoop == nil {
		return nil, fmt.Errorf("scoop not installed")
	}
	return a.scoop.SearchPackages(keyword)
}

// SearchPackagesInBucket searches for packages in a specific bucket
func (a *App) SearchPackagesInBucket(keyword string, bucket string) ([]scoop.SearchResult, error) {
	if a.scoop == nil {
		return nil, fmt.Errorf("scoop not installed")
	}
	return a.scoop.SearchPackagesInBucket(keyword, bucket)
}

// GetPackageInfo gets detailed info about a package
func (a *App) GetPackageInfo(name string) (*scoop.PackageDetail, error) {
	if a.scoop == nil {
		return nil, fmt.Errorf("scoop not installed")
	}
	return a.scoop.GetPackageInfo(name)
}

// InstallPackage installs a package
func (a *App) InstallPackage(name string) error {
	if a.scoop == nil {
		return fmt.Errorf("scoop not installed")
	}

	err := a.scoop.InstallPackage(name, func(line string) {
		runtime.EventsEmit(a.ctx, "install-progress", map[string]interface{}{
			"package": name,
			"line":    line,
		})
	})

	if a.history != nil {
		a.history.AddEntry("install", name, "", err == nil)
	}

	return err
}

// UninstallPackage uninstalls a package
func (a *App) UninstallPackage(name string) error {
	if a.scoop == nil {
		return fmt.Errorf("scoop not installed")
	}

	err := a.scoop.UninstallPackage(name, func(line string) {
		runtime.EventsEmit(a.ctx, "uninstall-progress", map[string]interface{}{
			"package": name,
			"line":    line,
		})
	})

	if a.history != nil {
		a.history.AddEntry("uninstall", name, "", err == nil)
	}

	return err
}

// UpdatePackage updates a specific package
func (a *App) UpdatePackage(name string) error {
	if a.scoop == nil {
		return fmt.Errorf("scoop not installed")
	}

	err := a.scoop.UpdatePackage(name, func(line string) {
		runtime.EventsEmit(a.ctx, "update-progress", map[string]interface{}{
			"package": name,
			"line":    line,
		})
	})

	if a.history != nil {
		a.history.AddEntry("update", name, "", err == nil)
	}

	return err
}

// UpdateAll updates all packages
func (a *App) UpdateAll() error {
	if a.scoop == nil {
		return fmt.Errorf("scoop not installed")
	}

	err := a.scoop.UpdateAll(func(line string) {
		runtime.EventsEmit(a.ctx, "update-all-progress", map[string]interface{}{
			"line": line,
		})
	})

	if a.history != nil {
		a.history.AddEntry("update", "*", "", err == nil)
	}

	return err
}

// GetInstalledPackages returns installed packages (cached for 30s, falls back to disk cache)
func (a *App) GetInstalledPackages() ([]scoop.InstalledPackage, error) {
	if a.scoop == nil {
		return nil, fmt.Errorf("scoop not installed")
	}
	return getCacheOrDiskOrFetch(a, "installed", "installed", 30*time.Second, a.scoop.GetInstalledPackages)
}

// GetUpdatablePackages returns packages with updates (cached for 60s, falls back to disk cache)
func (a *App) GetUpdatablePackages() ([]scoop.InstalledPackage, error) {
	if a.scoop == nil {
		return nil, fmt.Errorf("scoop not installed")
	}
	return getCacheOrDiskOrFetch(a, "updatable", "updatable", 60*time.Second, a.scoop.GetUpdatablePackages)
}

// ==================== Bucket Management ====================

// ListBuckets returns all buckets (cached for 60s, falls back to disk cache)
func (a *App) ListBuckets() ([]scoop.Bucket, error) {
	if a.scoop == nil {
		return nil, fmt.Errorf("scoop not installed")
	}
	return getCacheOrDiskOrFetch(a, "buckets", "buckets", 60*time.Second, a.scoop.ListBuckets)
}

// AddBucket adds a new bucket
func (a *App) AddBucket(name, repo string) error {
	if a.scoop == nil {
		return fmt.Errorf("scoop not installed")
	}

	err := a.scoop.AddBucket(name, repo, func(line string) {
		runtime.EventsEmit(a.ctx, "bucket-progress", map[string]interface{}{
			"action": "add",
			"bucket": name,
			"line":   line,
		})
	})

	if a.history != nil {
		a.history.AddEntry("bucket_add", name, "", err == nil)
	}

	return err
}

// RemoveBucket removes a bucket
func (a *App) RemoveBucket(name string) error {
	if a.scoop == nil {
		return fmt.Errorf("scoop not installed")
	}

	err := a.scoop.RemoveBucket(name, func(line string) {
		runtime.EventsEmit(a.ctx, "bucket-progress", map[string]interface{}{
			"action": "remove",
			"bucket": name,
			"line":   line,
		})
	})

	if a.history != nil {
		a.history.AddEntry("bucket_remove", name, "", err == nil)
	}

	return err
}

// ==================== Refresh ====================

// RefreshResult contains the result of a cache refresh
type RefreshResult struct {
	Installed int `json:"installed"`
	Updatable int `json:"updatable"`
	Buckets   int `json:"buckets"`
}

// RefreshAll refreshes all cached data from scoop and saves to disk.
// Returns counts of each data type. This is meant to be called in the background.
func (a *App) RefreshAll() (*RefreshResult, error) {
	if a.scoop == nil {
		return nil, fmt.Errorf("scoop not installed")
	}

	result := &RefreshResult{}

	// Refresh installed packages
	installed, err := a.scoop.GetInstalledPackages()
	if err == nil {
		a.setCacheAndDisk("installed", "installed", installed)
		result.Installed = len(installed)
	}

	// Refresh buckets
	buckets, err := a.scoop.ListBuckets()
	if err == nil {
		a.setCacheAndDisk("buckets", "buckets", buckets)
		result.Buckets = len(buckets)
	}

	// Refresh updatable packages
	updatable, err := a.scoop.GetUpdatablePackages()
	if err == nil {
		a.setCacheAndDisk("updatable", "updatable", updatable)
		result.Updatable = len(updatable)
	}

	// Emit event so frontend knows data has been refreshed
	runtime.EventsEmit(a.ctx, "cache-refreshed", result)

	return result, nil
}

// GetCacheAge returns the age of cached data in seconds (for UI display)
func (a *App) GetCacheAge(key string) (int, error) {
	a.mu.RLock()
	defer a.mu.RUnlock()
	if entry, ok := a.cache[key]; ok {
		return int(time.Since(entry.timestamp).Seconds()), nil
	}
	return -1, nil
}

// ==================== History ====================

// GetHistory returns paginated history
func (a *App) GetHistory(page, pageSize int) (*history.Page, error) {
	if a.history == nil {
		return &history.Page{}, nil
	}
	return a.history.GetHistory(page, pageSize), nil
}

// ==================== Config ====================

// GetConfig returns the current configuration
func (a *App) GetConfig() (*config.Config, error) {
	if a.config == nil {
		return config.DefaultConfig(), nil
	}
	return a.config.Config, nil
}

// SaveConfig saves the configuration
func (a *App) SaveConfig(cfg *config.Config) error {
	if a.config == nil {
		return fmt.Errorf("config manager not initialized")
	}
	a.config.Config = cfg
	// Update proxy on scoop client
	if a.scoop != nil {
		a.scoop.SetProxy(cfg.Proxy)
	}
	return a.config.Save()
}
