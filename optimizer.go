package main

// NaiveBatches keeps one draw call per instance, preserving submission order.
func NaiveBatches(instances []Instance) []Batch {
	batches := make([]Batch, 0, len(instances))
	for _, inst := range instances {
		batches = append(batches, Batch{Material: inst.Material, Instances: []Instance{inst}})
	}
	return batches
}

// SafeMergeBatches merges adjacent same-material runs only.
//
// Material identity never changes. Batch order follows the original submission
// order, and instances inside a batch keep their relative order, so the depth
// buffer still resolves every occlusion exactly as it did before merging.
func SafeMergeBatches(instances []Instance) []Batch {
	if len(instances) == 0 {
		return nil
	}
	batches := make([]Batch, 0)
	current := Batch{Material: instances[0].Material, Instances: []Instance{instances[0]}}
	for i := 1; i < len(instances); i++ {
		inst := instances[i]
		if inst.Material == current.Material {
			current.Instances = append(current.Instances, inst)
			continue
		}
		batches = append(batches, current)
		current = Batch{Material: inst.Material, Instances: []Instance{inst}}
	}
	return append(batches, current)
}

// UnsafeGlobalBatches regroups every instance by material, ignoring draw order.
// It maximally reduces batches but can reorder occlusion and blend relationships.
func UnsafeGlobalBatches(instances []Instance) []Batch {
	groups := map[int][]Instance{}
	order := make([]int, 0)
	for _, inst := range instances {
		if _, seen := groups[inst.Material]; !seen {
			order = append(order, inst.Material)
		}
		groups[inst.Material] = append(groups[inst.Material], inst)
	}
	batches := make([]Batch, 0, len(order))
	for _, material := range order {
		batches = append(batches, Batch{Material: material, Instances: groups[material]})
	}
	return batches
}

// CompressInstances performs conservative inclusive frustum culling.
//
// Any AABB touching the view volume is retained, including edge-touching
// objects. Only boxes strictly outside every frustum plane are removed, and
// surviving instances keep their original order and IDs.
func CompressInstances(instances []Instance, cam Camera) (kept, culled []Instance) {
	frustum := cam.FrustumBounds()
	kept = make([]Instance, 0, len(instances))
	culled = make([]Instance, 0)
	for _, inst := range instances {
		if inst.WorldBounds().Intersects(frustum) {
			kept = append(kept, inst)
		} else {
			culled = append(culled, inst)
		}
	}
	return kept, culled
}

// StrictExclusiveCull demonstrates the boundary bug that the production path
// avoids: boxes merely touching a frustum plane are incorrectly dropped.
func StrictExclusiveCull(instances []Instance, cam Camera) (kept, culled []Instance) {
	frustum := cam.FrustumBounds()
	kept = make([]Instance, 0, len(instances))
	culled = make([]Instance, 0)
	for _, inst := range instances {
		b := inst.WorldBounds()
		strictInside := b.Min.X > frustum.Min.X && b.Max.X < frustum.Max.X &&
			b.Min.Y > frustum.Min.Y && b.Max.Y < frustum.Max.Y &&
			b.Min.Z > frustum.Min.Z && b.Max.Z < frustum.Max.Z
		if strictInside {
			kept = append(kept, inst)
		} else {
			culled = append(culled, inst)
		}
	}
	return kept, culled
}
