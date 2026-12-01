// Copyright 2026 The Carvel Authors.
// SPDX-License-Identifier: Apache-2.0

package image

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"

	ctlconf "carvel.dev/kbld/pkg/kbld/config"
	"github.com/stretchr/testify/require"
)

const (
	builtImageURL  = "built-image"
	expectedBuilds = 1
	singleBuild    = 1
)

type countingImage struct {
	calls int
}

func (i *countingImage) URL() (string, []ctlconf.Origin, error) {
	i.calls++
	return builtImageURL, nil, nil
}

type slowCountingImage struct {
	calls atomic.Int32
}

func (i *slowCountingImage) URL() (string, []ctlconf.Origin, error) {
	i.calls.Add(singleBuild)
	time.Sleep(time.Millisecond)
	return builtImageURL, nil, nil
}

func TestBuildCacheDeduplicatesInFlightBuilds(t *testing.T) {
	const concurrentBuilds = 2

	inner := &slowCountingImage{}
	cache := newBuildCache()
	errs := make(chan error, concurrentBuilds)
	var work sync.WaitGroup

	for range concurrentBuilds {
		work.Add(singleBuild)
		go func() {
			defer work.Done()
			subject := cachedBuildImage{
				key: "image", image: inner, cache: cache,
			}
			_, _, err := subject.URL()
			errs <- err
		}()
	}

	work.Wait()
	close(errs)
	for err := range errs {
		require.NoError(t, err)
	}
	require.Equal(t, int32(expectedBuilds), inner.calls.Load())
}

func TestBuildCacheDeduplicatesCompletedBuilds(t *testing.T) {
	inner := &countingImage{}
	subject := cachedBuildImage{
		key:   "image",
		image: inner,
		cache: newBuildCache(),
	}

	url, _, err := subject.URL()
	require.NoError(t, err)
	require.Equal(t, builtImageURL, url)

	url, _, err = subject.URL()
	require.NoError(t, err)
	require.Equal(t, builtImageURL, url)
	require.Equal(t, expectedBuilds, inner.calls)
}
