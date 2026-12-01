// Copyright 2026 The Carvel Authors.
// SPDX-License-Identifier: Apache-2.0

package docker

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	ctlconf "carvel.dev/kbld/pkg/kbld/config"
	ctllog "carvel.dev/kbld/pkg/kbld/logger"
	"github.com/stretchr/testify/require"
)

func TestBuildxPushUsesDigestFromMetadataFile(t *testing.T) {
	const (
		executablePerm     = 0o755
		sha256DigestLength = 64
	)

	digest := strings.Repeat("a", sha256DigestLength)
	fakeBinDir := t.TempDir()
	fakeDocker := fmt.Sprintf(`#!/bin/sh
for arg in "$@"; do
	if [ "$arg" = "--help" ]; then
		echo "      --metadata-file string"
		exit 0
	fi
done
while [ "$#" -gt 0 ]; do
	if [ "$1" = "--metadata-file" ]; then
		shift
		printf '%%s' '{"containerimage.digest":"sha256:%s"}' > "$1"
	fi
	shift
done
echo '#11 pushing docker.io/example/simple-app:tag with docker' >&2
`, digest)

	fakeDockerPath := filepath.Join(fakeBinDir, "docker")
	err := os.WriteFile(fakeDockerPath, []byte(fakeDocker), executablePerm)
	require.NoError(t, err)
	t.Setenv("PATH", fakeBinDir+string(os.PathListSeparator)+os.Getenv("PATH"))

	logger := ctllog.NewLogger(&bytes.Buffer{})
	buildx := NewBuildx(New(logger), logger)
	result, err := buildx.BuildAndOptionallyPush(
		"simple-app",
		t.TempDir(),
		&ctlconf.ImageDestination{NewImage: "example.com/simple-app"},
		ctlconf.SourceDockerBuildxOpts{},
	)

	require.NoError(t, err)
	require.Equal(t, "example.com/simple-app@sha256:"+digest, result)
}
