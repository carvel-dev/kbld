// Copyright 2026 The Carvel Authors.
// SPDX-License-Identifier: Apache-2.0

package resources_test

import (
	"testing"

	ctlres "carvel.dev/kbld/pkg/kbld/resources"
	"github.com/stretchr/testify/require"
)

func TestResourcesKeepLargeIntegers(t *testing.T) {
	const thing = `apiVersion: example.com/v1
kind: Thing
spec:
  id: 1234567890123456789
  ratio: 0.5
`
	const list = `apiVersion: v1
kind: List
items:
- apiVersion: example.com/v1
  kind: Thing
  spec:
    id: 1234567890123456789
    ratio: 0.5
`

	for _, input := range []string{thing, list} {
		rs, err := ctlres.NewResourcesFromBytes([]byte(input))
		require.NoError(t, err)
		require.NotEmpty(t, rs)

		for _, res := range rs {
			bs, err := res.DeepCopy().AsYAMLBytes()
			require.NoError(t, err)
			require.Equal(t, thing, string(bs))
		}
	}
}
