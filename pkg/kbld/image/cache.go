// Copyright 2026 The Carvel Authors.
// SPDX-License-Identifier: Apache-2.0

package image

import (
	"sync"

	ctlconf "carvel.dev/kbld/pkg/kbld/config"
)

type buildResult struct {
	url     string
	origins []ctlconf.Origin
}

type buildCall struct {
	done   chan struct{}
	result buildResult
	err    error
}

type buildCache struct {
	lock  sync.Mutex
	calls map[string]*buildCall
}

func newBuildCache() *buildCache {
	return &buildCache{calls: map[string]*buildCall{}}
}

func (c *buildCache) do(
	key string, build func() (string, []ctlconf.Origin, error),
) (string, []ctlconf.Origin, error) {
	c.lock.Lock()
	if call, found := c.calls[key]; found {
		c.lock.Unlock()
		<-call.done
		return call.result.url, call.result.origins, call.err
	}

	call := &buildCall{done: make(chan struct{})}
	c.calls[key] = call
	c.lock.Unlock()

	url, origins, err := build()
	call.result = buildResult{url: url, origins: origins}
	call.err = err
	close(call.done)

	if err != nil {
		c.lock.Lock()
		if c.calls[key] == call {
			delete(c.calls, key)
		}
		c.lock.Unlock()
	}

	return url, origins, err
}

type cachedBuildImage struct {
	key   string
	image Image
	cache *buildCache
}

func (i cachedBuildImage) URL() (string, []ctlconf.Origin, error) {
	return i.cache.do(i.key, i.image.URL)
}
