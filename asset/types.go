package asset

// Kind identifies the kind of a render asset.
type Kind string

const (
	KindTexture  Kind = "texture"
	KindMaterial Kind = "material"
	KindMesh     Kind = "mesh"
	KindScene    Kind = "scene"
)

// Asset is one render asset node participating in a dependency graph.
type Asset struct {
	ID   string `json:"id"`
	Kind Kind   `json:"kind"`

	// Texture fields.
	Color  [3]uint8 `json:"color,omitempty"`
	Source string   `json:"source,omitempty"` // texture payload file inside the package

	// Material fields.
	TextureID string `json:"textureId,omitempty"`

	// Mesh fields.
	MaterialID string `json:"materialId,omitempty"`

	// Scene fields.
	Nodes []Node `json:"nodes,omitempty"`
}

// Node is an instance inside a scene graph.
type Node struct {
	Name     string `json:"name"`
	MeshID   string `json:"meshId,omitempty"`
	ParentID string `json:"parentId,omitempty"`
}

// Refs returns the dependency edges (referenced asset IDs) of this asset.
func (a *Asset) Refs() []string {
	var refs []string
	switch a.Kind {
	case KindMaterial:
		if a.TextureID != "" {
			refs = append(refs, a.TextureID)
		}
	case KindMesh:
		if a.MaterialID != "" {
			refs = append(refs, a.MaterialID)
		}
	case KindScene:
		seen := map[string]bool{}
		for _, node := range a.Nodes {
			// Only cross-asset references (to meshes) belong to the asset
			// dependency graph. Parent links are intra-scene edges and are
			// validated separately by the scene-graph cycle detector.
			if node.MeshID != "" && !seen[node.MeshID] {
				seen[node.MeshID] = true
				refs = append(refs, node.MeshID)
			}
		}
	}
	return refs
}

// Input is a collection of assets before scanning and packaging.
type Input struct {
	Name   string   `json:"name"`
	Assets []*Asset `json:"assets"`
}

// Find returns the asset with the given id, or nil.
func (in *Input) Find(id string) *Asset {
	for _, a := range in.Assets {
		if a.ID == id {
			return a
		}
	}
	return nil
}
