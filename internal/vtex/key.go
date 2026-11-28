package vtex

import "fmt"

// Key identifies one page of one texture at one mip level.
// Mip zero is the finest level. The page grid halves at each coarser mip.
type Key struct {
	Texture int
	Mip     int
	X       int
	Y       int
}

func (k Key) String() string {
	return fmt.Sprintf("t%d/m%d/%d,%d", k.Texture, k.Mip, k.X, k.Y)
}

// Parent returns the page that covers k at the next coarser mip.
func (k Key) Parent() (Key, bool) {
	if k.Mip >= MaxMip {
		return Key{}, false
	}
	return Key{Texture: k.Texture, Mip: k.Mip + 1, X: k.X / 2, Y: k.Y / 2}, true
}

// Ancestors returns parent, grandparent, ... root.
func (k Key) Ancestors() []Key {
	out := make([]Key, 0, MaxMip-k.Mip)
	for cur := k; cur.Mip < MaxMip; {
		parent, _ := cur.Parent()
		out = append(out, parent)
		cur = parent
	}
	return out
}

func (k Key) HasAncestor(candidate Key) bool {
	for _, ancestor := range k.Ancestors() {
		if ancestor == candidate {
			return true
		}
	}
	return false
}

// Texture describes a small virtual texture used by the demo.
type Texture struct {
	ID       int
	PagesX   int
	PagesY   int
	PageSize int
}

// MaxMip is the coarsest level for the 4x4-page demo texture.
const MaxMip = 2

func DemoTexture() Texture {
	return Texture{ID: 0, PagesX: 4, PagesY: 4, PageSize: 128}
}

func (t Texture) PagesAt(mip int) (int, int, bool) {
	if mip < 0 || mip > MaxMip {
		return 0, 0, false
	}
	return t.PagesX >> mip, t.PagesY >> mip, true
}

func (t Texture) KeyAt(mip, x, y int) (Key, bool) {
	nx, ny, ok := t.PagesAt(mip)
	if !ok || x < 0 || y < 0 || x >= nx || y >= ny {
		return Key{}, false
	}
	return Key{Texture: t.ID, Mip: mip, X: x, Y: y}, true
}

// PageBytes is the physical footprint reserved for a page. Padding pages to
// 64 KiB makes the memory curve easy to read while keeping the demo small.
func (t Texture) PageBytes() int {
	const pageBytes = 64 * 1024
	return pageBytes
}

func (t Texture) AllKeys() []Key {
	var keys []Key
	for mip := 0; mip <= MaxMip; mip++ {
		nx, ny, _ := t.PagesAt(mip)
		for y := 0; y < ny; y++ {
			for x := 0; x < nx; x++ {
				key, _ := t.KeyAt(mip, x, y)
				keys = append(keys, key)
			}
		}
	}
	sortKeys(keys)
	return keys
}
