package compact

import (
	"fmt"
	"path/filepath"
	"sync"
	"testing"
)

func TestBundleEviction(t *testing.T) {
	dir := t.TempDir()
	cache := newBundleCache(2)
	var keys [3]bundleKey
	for i := range keys {
		keys[i] = bundleKey{dir: dir, level: i}
		writeBundle(t, dir, fmt.Sprintf("L%02d/R0000C0000.bundle", i), testBundle())
	}
	defer cache.close()
	read := func(i int) {
		t.Helper()
		if _, err := cache.read(keys[i], TileQuery{Z: i, Y: 1}, 2); err != nil {
			t.Fatal(err)
		}
	}
	read(0)
	read(1)
	first, second := cache.entries[keys[0]], cache.entries[keys[1]]
	read(0)
	read(2)
	if len(cache.entries) != 2 || cache.entries[keys[0]] != first || cache.entries[keys[1]] != nil {
		t.Fatal("expected the two most recently read bundles")
	}
	if _, err := second.file.Stat(); err == nil {
		t.Fatal("evicted file is still open")
	}
	if err := cache.close(); err != nil {
		t.Fatal(err)
	}
	if _, err := first.file.Stat(); err == nil {
		t.Fatal("file is still open after close")
	}
}

func TestCloseAndReopen(t *testing.T) {
	dir := t.TempDir()
	name := filepath.Join("L01", "R0000C0000.bundle")
	q := TileQuery{Z: 1, Y: 1}
	writeBundle(t, dir, name, testBundle())
	if _, err := q.GetCompactCache(2, dir); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		if err := CloseBundles(); err != nil {
			t.Fatal(err)
		}
	}
	data := testBundle()
	data[85] = 3
	copy(data[100:], "new")
	writeBundle(t, dir, name, data)
	if got, err := q.GetCompactCache(2, dir); err != nil || string(got) != "new" {
		t.Fatalf("after reopening: got %q, %v", got, err)
	}
}

func TestConcurrentReadsAndClose(t *testing.T) {
	dir := t.TempDir()
	cache := newBundleCache(2)
	var keys [3]bundleKey
	for i := range keys {
		data := testBundle()
		data[100] = byte(i)
		keys[i] = bundleKey{dir: dir, level: i}
		writeBundle(t, dir, fmt.Sprintf("L%02d/R0000C0000.bundle", i), data)
	}
	defer cache.close()
	start := make(chan struct{})
	var wg sync.WaitGroup
	for worker := 0; worker < 8; worker++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			for j := 0; j < 30; j++ {
				i := (j + worker) % len(keys)
				got, err := cache.read(keys[i], TileQuery{Z: i, Y: 1}, 2)
				if err != nil || len(got) != 6 || got[0] != byte(i) {
					t.Errorf("level %d: got %v, %v", i, got, err)
					return
				}
				if j%10 == 0 {
					if err := cache.close(); err != nil {
						t.Error(err)
						return
					}
				}
			}
		}()
	}
	close(start)
	wg.Wait()
}
