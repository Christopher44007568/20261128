// Package terrain builds seeded mountain height fields, freezes a continuous
// drainage network per seed, and applies budgeted local erosion.
//
// The key invariant is that FlowNetwork belongs to exactly one Terrain and one
// seed. Erosion never silently rebuilds or shares that network, so rendering a
// later frame cannot move a valley onto a newly computed, noisy drainage path.
package terrain
