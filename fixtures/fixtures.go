package fixtures

import "assetpack/asset"

// Package names used for the three comparison packages.
const (
	NameComplete       = "complete-package"
	NameMissingTexture = "missing-texture-package"
	NameCycle          = "cycle-package"
	NameDuplicateID    = "duplicate-id-package"
)

// Complete returns a healthy dependency chain:
// scene -> meshes -> materials -> textures, with parent links.
func Complete() *asset.Input {
	return &asset.Input{
		Name: NameComplete,
		Assets: []*asset.Asset{
			{ID: "tex-brick", Kind: asset.KindTexture, Color: [3]uint8{180, 90, 60}},
			{ID: "tex-metal", Kind: asset.KindTexture, Color: [3]uint8{120, 130, 140}},
			{ID: "mat-brick", Kind: asset.KindMaterial, TextureID: "tex-brick"},
			{ID: "mat-metal", Kind: asset.KindMaterial, TextureID: "tex-metal"},
			{ID: "mesh-wall", Kind: asset.KindMesh, MaterialID: "mat-brick"},
			{ID: "mesh-gear", Kind: asset.KindMesh, MaterialID: "mat-metal"},
			{
				ID:   "scene-main",
				Kind: asset.KindScene,
				Nodes: []asset.Node{
					{Name: "root", MeshID: "mesh-wall"},
					{Name: "gear", MeshID: "mesh-gear", ParentID: "root"},
				},
			},
		},
	}
}

// MissingTexture is the same topology as Complete but one material points at a
// texture id that does not exist, and another material has no texture at all.
func MissingTexture() *asset.Input {
	return &asset.Input{
		Name: NameMissingTexture,
		Assets: []*asset.Asset{
			{ID: "tex-brick", Kind: asset.KindTexture, Color: [3]uint8{180, 90, 60}},
			// tex-metal is intentionally absent.
			{ID: "mat-brick", Kind: asset.KindMaterial, TextureID: "tex-brick"},
			{ID: "mat-metal", Kind: asset.KindMaterial, TextureID: "tex-missing"},
			{ID: "mat-plain", Kind: asset.KindMaterial},
			{ID: "mesh-wall", Kind: asset.KindMesh, MaterialID: "mat-brick"},
			{ID: "mesh-gear", Kind: asset.KindMesh, MaterialID: "mat-metal"},
			{ID: "mesh-plain", Kind: asset.KindMesh, MaterialID: "mat-plain"},
			{
				ID:   "scene-main",
				Kind: asset.KindScene,
				Nodes: []asset.Node{
					{Name: "root", MeshID: "mesh-wall"},
					{Name: "gear", MeshID: "mesh-gear", ParentID: "root"},
					{Name: "plain", MeshID: "mesh-plain", ParentID: "root"},
				},
			},
		},
	}
}

// Cycle contains a scene graph loop: two scene nodes parent each other, which
// makes topological traversal impossible. The material/mesh chain itself stays
// healthy so the cycle is the single, clearly located problem source.
func Cycle() *asset.Input {
	return &asset.Input{
		Name: NameCycle,
		Assets: []*asset.Asset{
			{ID: "tex-a", Kind: asset.KindTexture, Color: [3]uint8{70, 140, 200}},
			{ID: "mat-a", Kind: asset.KindMaterial, TextureID: "tex-a"},
			{ID: "mesh-ok", Kind: asset.KindMesh, MaterialID: "mat-a"},
			{
				ID:   "scene-loop",
				Kind: asset.KindScene,
				Nodes: []asset.Node{
					{Name: "alpha", MeshID: "mesh-ok", ParentID: "beta"},
					{Name: "beta", MeshID: "mesh-ok", ParentID: "alpha"},
				},
			},
		},
	}
}

// DuplicateID shares one id across two textures so duplicate detection can be
// exercised independently of the three comparison packages.
func DuplicateID() *asset.Input {
	return &asset.Input{
		Name: NameDuplicateID,
		Assets: []*asset.Asset{
			{ID: "tex-dup", Kind: asset.KindTexture, Color: [3]uint8{10, 20, 30}},
			{ID: "tex-dup", Kind: asset.KindTexture, Color: [3]uint8{200, 200, 10}},
			{ID: "mat-a", Kind: asset.KindMaterial, TextureID: "tex-dup"},
			{ID: "mesh-a", Kind: asset.KindMesh, MaterialID: "mat-a"},
		},
	}
}
