package dumps

import (
	"context"
	"fmt"
	"net/url"
	"sync"
	"time"
)

const (
	commitTTL          = time.Minute
	maxStale           = 10 * time.Minute
	maxHistoricalDumps = 8
	LatestRef          = "main"
)

type CommitTarget struct {
	Owner, Repo, Ref, Path string
}

type shaEntry struct {
	sha string
	at  time.Time
}

type dumpEntry struct {
	value     any
	sha       string
	storedAt  time.Time
	checkedAt time.Time
}

type call struct {
	done  chan struct{}
	value any
	err   error
}

var (
	mu         sync.Mutex
	shaCache   = map[string]shaEntry{}
	dumpCache  = map[string]dumpEntry{}
	historical = map[string]any{}
	histOrder  []string
	inflight   = map[string]*call{}
	refreshing = map[string]bool{}
)

func LatestCommitSHA(ctx context.Context, t CommitTarget) string {
	key := fmt.Sprintf("%s/%s@%s:%s", t.Owner, t.Repo, t.Ref, t.Path)
	mu.Lock()
	hit, ok := shaCache[key]
	mu.Unlock()
	if ok && time.Since(hit.at) < commitTTL {
		return hit.sha
	}
	q := url.Values{"sha": {t.Ref}, "per_page": {"1"}}
	if t.Path != "" {
		q.Set("path", t.Path)
	}
	rows, err := FetchJSON[[]struct {
		SHA string `json:"sha"`
	}](ctx, fmt.Sprintf("https://api.github.com/repos/%s/%s/commits?%s", t.Owner, t.Repo, q.Encode()))
	if err != nil || len(rows) == 0 || rows[0].SHA == "" {
		return hit.sha
	}
	mu.Lock()
	shaCache[key] = shaEntry{rows[0].SHA, time.Now()}
	mu.Unlock()
	return rows[0].SHA
}

func Cached[T any](ctx context.Context, key string, target CommitTarget, load func(context.Context) (T, error)) (T, error) {
	mu.Lock()
	if c, ok := inflight[key]; ok {
		mu.Unlock()
		<-c.done
		v, _ := c.value.(T)
		return v, c.err
	}
	c := &call{done: make(chan struct{})}
	inflight[key] = c
	mu.Unlock()

	v, err := cachedLoad(context.WithoutCancel(ctx), key, target, load)
	c.value, c.err = v, err
	mu.Lock()
	delete(inflight, key)
	mu.Unlock()
	close(c.done)
	return v, err
}

func cachedLoad[T any](ctx context.Context, key string, target CommitTarget, load func(context.Context) (T, error)) (T, error) {
	if target.Ref != LatestRef {
		mu.Lock()
		if v, ok := historical[key]; ok {
			touch(key)
			mu.Unlock()
			return v.(T), nil
		}
		mu.Unlock()
		v, err := load(ctx)
		if err != nil {
			return v, err
		}
		mu.Lock()
		historical[key] = v
		touch(key)
		if len(histOrder) > maxHistoricalDumps {
			delete(historical, histOrder[0])
			histOrder = histOrder[1:]
		}
		mu.Unlock()
		return v, nil
	}

	mu.Lock()
	entry, ok := dumpCache[key]
	mu.Unlock()
	if ok {
		if time.Since(entry.checkedAt) >= commitTTL {
			revalidate(key, target, entry, load)
		}
		return entry.value.(T), nil
	}
	v, err := load(ctx)
	if err != nil {
		return v, err
	}
	sha := LatestCommitSHA(ctx, target)
	now := time.Now()
	mu.Lock()
	dumpCache[key] = dumpEntry{v, sha, now, now}
	mu.Unlock()
	return v, nil
}

func revalidate[T any](key string, target CommitTarget, entry dumpEntry, load func(context.Context) (T, error)) {
	mu.Lock()
	if refreshing[key] {
		mu.Unlock()
		return
	}
	refreshing[key] = true
	mu.Unlock()

	go func() {
		defer func() {
			mu.Lock()
			delete(refreshing, key)
			mu.Unlock()
		}()
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()
		sha := LatestCommitSHA(ctx, target)
		now := time.Now()
		if (sha == "" || sha == entry.sha) && time.Since(entry.storedAt) < maxStale {
			mu.Lock()
			e := dumpCache[key]
			e.checkedAt = now
			dumpCache[key] = e
			mu.Unlock()
			return
		}
		v, err := load(ctx)
		mu.Lock()
		defer mu.Unlock()
		if err != nil {
			e := dumpCache[key]
			e.checkedAt = now
			dumpCache[key] = e
			return
		}
		dumpCache[key] = dumpEntry{v, sha, now, now}
	}()
}

func touch(key string) {
	for i, k := range histOrder {
		if k == key {
			histOrder = append(histOrder[:i], histOrder[i+1:]...)
			break
		}
	}
	histOrder = append(histOrder, key)
}
