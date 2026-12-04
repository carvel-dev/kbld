// Copyright 2026 The Carvel Authors.
// SPDX-License-Identifier: Apache-2.0

package config_test

import (
	"testing"

	ctlconf "carvel.dev/kbld/pkg/kbld/config"
	ctlres "carvel.dev/kbld/pkg/kbld/resources"
	"github.com/stretchr/testify/require"
)

func TestConfigRejectsUnknownFields(t *testing.T) {
	res := ctlres.MustNewResourceFromBytes([]byte(`
apiVersion: kbld.k14s.io/v1alpha1
kind: Config
unknownField: true
`))

	_, err := ctlconf.NewConfigFromResource(res)
	require.Error(t, err)
	require.Contains(t, err.Error(), "unknownField")
}

func TestConfigRejectsUnknownNestedFields(t *testing.T) {
	res := ctlres.MustNewResourceFromBytes([]byte(`
apiVersion: kbld.k14s.io/v1alpha1
kind: Config
sources:
- image: test
  path: .
  unknownSourceKey: true
`))

	_, err := ctlconf.NewConfigFromResource(res)
	require.Error(t, err)
	require.Contains(t, err.Error(), "unknownSourceKey")
}

func TestConfigAcceptsKnownFields(t *testing.T) {
	res := ctlres.MustNewResourceFromBytes([]byte(`
apiVersion: kbld.k14s.io/v1alpha1
kind: Config
sources:
- image: test
  path: .
  docker:
    build:
      noCache: true
      rawOptions: ["--pull"]
overrides:
- image: test
  newImage: example.com/test
destinations:
- image: test
  newImage: example.com/test
searchRules:
- keyMatcher:
    name: image
`))

	_, err := ctlconf.NewConfigFromResource(res)
	require.NoError(t, err)
}
