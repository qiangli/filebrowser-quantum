//go:build fbembed_external_assets

package fbembed

import (
	"errors"
	"io/fs"
)

// EmbeddedAssets reports whether dist.zip is compiled into this binary.
const EmbeddedAssets = false

// ErrNoAssets is returned when fbembed is built with -tags fbembed_external_assets
// and the caller did not supply Options.Assets.
var ErrNoAssets = errors.New("fbembed: frontend assets are not embedded; pass Options.Assets")

// distFS returns ErrNoAssets when dist.zip is excluded from the binary.
func distFS() (fs.FS, error) {
	return nil, ErrNoAssets
}

// assetsSource is the fallback asset FS New() uses when Options.Assets is nil.
var assetsSource = distFS
