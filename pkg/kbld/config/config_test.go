// Copyright 2026 The Carvel Authors.
// SPDX-License-Identifier: Apache-2.0

package config_test

import (
	"testing"

	ctlconf "carvel.dev/kbld/pkg/kbld/config"
	ctlres "carvel.dev/kbld/pkg/kbld/resources"
	"github.com/stretchr/testify/require"
)

func TestDestinationNewImageDefault(t *testing.T) {
	res := ctlres.MustNewResourceFromBytes([]byte(`
apiVersion: kbld.k14s.io/v1alpha1
kind: Config
destinations:
- image: reg.example/by-image
- imageRepo: reg.example/by-repo
- imageRepo: app
  newImage: reg.example/explicit
`))

	config, err := ctlconf.NewConfigFromResource(res)
	require.NoError(t, err)

	var newImages []string
	for _, dst := range config.Destinations {
		newImages = append(newImages, dst.NewImage)
	}
	require.Equal(t, []string{
		"reg.example/by-image",
		"reg.example/by-repo",
		"reg.example/explicit",
	}, newImages)
}
