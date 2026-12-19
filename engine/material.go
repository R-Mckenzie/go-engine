package engine

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
	"strings"
)

// MaterialOptions overrides sibling discovery for a sprite or tile atlas.
// Paths are relative to the asset filesystem root. Explicit paths are required
// to exist, even when NoDiscovery disables lookup of unspecified maps.
type MaterialOptions struct {
	Normal, Emission string
	NoDiscovery      bool
}

type material struct {
	normal, emission *Texture
}

func (a *Assets) material(name string, diffuse Image, opts MaterialOptions) (material, error) {
	stem := strings.TrimSuffix(name, path.Ext(name))
	load := func(file, suffix string) (*Texture, error) {
		optional := file == ""
		if optional {
			file = stem + suffix
			if opts.NoDiscovery || (a.edits == nil && a.missingMaps[file]) {
				return nil, nil
			}
		}
		tex, err := a.Texture(file)
		if optional && errors.Is(err, fs.ErrNotExist) {
			a.missingMaps[file] = true
			return nil, nil
		}
		if err != nil {
			return nil, fmt.Errorf("material %q for %q: %w", file, name, err)
		}
		img := tex.image
		if img.width != diffuse.width || img.height != diffuse.height {
			return nil, fmt.Errorf("material %q is %gx%g pixels; expected %gx%g to match %q", file, img.width, img.height, diffuse.width, diffuse.height, name)
		}
		return &tex, nil
	}
	normal, err := load(opts.Normal, "_n.png")
	if err != nil {
		return material{}, err
	}
	emission, err := load(opts.Emission, "_e.png")
	if err != nil {
		return material{}, err
	}
	return material{normal, emission}, nil
}
