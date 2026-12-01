// Copyright 2024 The Carvel Authors.
// SPDX-License-Identifier: Apache-2.0

package image

import (
	"fmt"

	ctlconf "carvel.dev/kbld/pkg/kbld/config"
	ctlreg "carvel.dev/kbld/pkg/kbld/registry"
	regname "github.com/google/go-containerregistry/pkg/name"
)

// ResolvedImage represents an image that will be resolved into url+digest
type ResolvedImage struct {
	url      string
	registry ctlreg.Registry
	keepTag  bool
}

func NewResolvedImage(url string, registry ctlreg.Registry) ResolvedImage {
	return ResolvedImage{url: url, registry: registry}
}

// NewResolvedImageKeepingTag returns an image resolver that preserves tags.
func NewResolvedImageKeepingTag(
	url string, registry ctlreg.Registry) ResolvedImage {
	return ResolvedImage{url: url, registry: registry, keepTag: true}
}

func (i ResolvedImage) URL() (string, []ctlconf.Origin, error) {
	tag, err := regname.NewTag(i.url, regname.WeakValidation)
	if err != nil {
		return "", nil, err
	}

	imgDescriptor, err := i.registry.Generic(tag)
	if err != nil {
		return "", nil, err
	}

	// Resolve image second time because some older registry can
	// return "random" digests that change for every request.
	// See https://carvel.dev/kbld/issues/21 for details.
	imgDescriptor2, err := i.registry.Generic(tag)
	if err != nil {
		return "", nil, err
	}

	if imgDescriptor.Digest.String() != imgDescriptor2.Digest.String() {
		return "", nil, fmt.Errorf("Expected digest resolution to be consistent over two separate requests")
	}

	imageURL := tag.Repository.String()
	digestedImage := NewDigestedImageFromParts(
		imageURL, imgDescriptor.Digest.String())
	if i.keepTag {
		digestedImage = NewDigestedImageFromPartsKeepingTag(
			imageURL+":"+tag.TagStr(), imgDescriptor.Digest.String())
	}

	url, origins, err := digestedImage.URL()
	if err != nil {
		return "", nil, err
	}

	origins = append(origins, ctlconf.Origin{Resolved: &ctlconf.OriginResolved{URL: i.url, Tag: tag.TagStr()}})

	return url, origins, nil
}
