// Copyright 2026 The Carvel Authors.
// SPDX-License-Identifier: Apache-2.0

package image_test

import (
	"testing"

	ctlimg "carvel.dev/kbld/pkg/kbld/image"
	"github.com/stretchr/testify/require"
)

func TestDigestedImageKeepingTag(t *testing.T) {
	digest := "sha256:4c76d88ca0e027a5fddedf9e56ec3599f8613469defb5a14" +
		"adaf2d0b1cfa848d"
	subject := ctlimg.NewDigestedImageFromPartsKeepingTag(
		"index.docker.io/library/nginx:1.14.2", digest)

	url, _, err := subject.URL()
	require.NoError(t, err)
	require.Equal(t, "index.docker.io/library/nginx:1.14.2@"+digest, url)
}
