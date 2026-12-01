// Copyright 2024 The Carvel Authors.
// SPDX-License-Identifier: Apache-2.0

package image

import (
	"fmt"
	"strings"

	ctlconf "carvel.dev/kbld/pkg/kbld/config"
	regname "github.com/google/go-containerregistry/pkg/name"
)

const digestSep = "@"

type DigestedImage struct {
	nameWithDigest regname.Digest
	parseErr       error
	keepTag        bool
}

var _ Image = DigestedImage{}

func MaybeNewDigestedImage(url string) *DigestedImage {
	nameWithDigest, err := regname.NewDigest(url, regname.WeakValidation)
	if err != nil {
		if strings.Contains(url, digestSep) {
			return &DigestedImage{
				nameWithDigest: nameWithDigest,
				parseErr: fmt.Errorf(
					"Expected valid digest reference, but found '%s', "+
						"reason: %s", url, err),
			}
		}
		return nil // not a reference with digest
	}
	return &DigestedImage{nameWithDigest: nameWithDigest}
}

func NewDigestedImageFromParts(url, digest string) DigestedImage {
	return buildDigestedImageFromParts(url, digest, false)
}

// NewDigestedImageFromPartsKeepingTag returns a digest image preserving
// its tag.
func NewDigestedImageFromPartsKeepingTag(url, digest string) DigestedImage {
	return buildDigestedImageFromParts(url, digest, true)
}

func buildDigestedImageFromParts(
	url, digest string, keepTag bool) DigestedImage {
	ref := url + digestSep + digest

	nameWithDigest, err := regname.NewDigest(ref, regname.WeakValidation)
	if err != nil {
		return DigestedImage{
			nameWithDigest: nameWithDigest,
			parseErr: fmt.Errorf(
				"Expected digest reference, but found '%s', "+
					"reason: %s", ref, err),
		}
	}
	return DigestedImage{nameWithDigest: nameWithDigest, keepTag: keepTag}
}

func (i DigestedImage) URL() (string, []ctlconf.Origin, error) {
	if i.parseErr != nil {
		return "", nil, i.parseErr
	}
	if i.keepTag {
		return i.nameWithDigest.String(), nil, nil
	}
	return i.nameWithDigest.Name(), nil, nil
}
