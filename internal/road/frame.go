package road

import "math"

// Frame is a rotation-minimizing parallel-transport frame at one station.
// T is the forward tangent, R the lateral (right) axis and U the up axis.
// The triple is orthonormal and right-handed: T x R = U.
type Frame struct {
	Pos Vec3
	T   Vec3
	R   Vec3
	U   Vec3
}

func initialFrame(t Vec3) Frame {
	ref := V(0, 0, 1)
	if math.Abs(t.Dot(ref)) > 0.95 {
		ref = V(1, 0, 0)
	}
	r := ref.Cross(t).Norm() // R = up x T
	u := t.Cross(r).Norm()   // U = T x R
	return Frame{T: t, R: r, U: u}
}

// transport rotates a frame from tangent t0 onto t1 by the shortest rotation,
// then re-orthogonalizes to remove numerical drift.
func transport(f Frame, t1 Vec3) Frame {
	axis := f.T.Cross(t1)
	sin := axis.Len()
	cos := math.Max(-1, math.Min(1, f.T.Dot(t1)))
	angle := math.Atan2(sin, cos)
	r, u := f.R, f.U
	if sin > 1e-12 {
		axis = axis.Scale(1 / sin)
		r = r.Rotate(axis, angle)
		u = u.Rotate(axis, angle)
	}
	// Orthogonalize against the new tangent (Gram-Schmidt), keeping U last so
	// T x R = U stays exactly right-handed.
	r = r.Sub(t1.Scale(r.Dot(t1))).Norm()
	u = t1.Cross(r).Norm()
	return Frame{T: t1, R: r, U: u}
}

// BuildFrames builds parallel-transport frames for sampled stations.
// For closed centerlines the residual twist accumulated around the loop is
// distributed evenly so the seam frame matches the start frame exactly.
func BuildFrames(stations []Station, closed bool) []Frame {
	n := len(stations)
	frames := make([]Frame, n)
	frames[0] = initialFrame(stations[0].Tangent)
	frames[0].Pos = stations[0].Pos
	for i := 1; i < n; i++ {
		frames[i] = transport(frames[i-1], stations[i].Tangent)
		frames[i].Pos = stations[i].Pos
	}

	if closed {
		frames = closeSeam(frames)
	}
	return frames
}

// closeSeam removes the holonomy twist of a closed parallel-transport loop.
// It integrates the relative rotation between successive frames, distributes
// the single net twist linearly over arc length, and then overwrites the final
// station with the start frame so the seam is bit-identical, not merely close.
func closeSeam(frames []Frame) []Frame {
	n := len(frames)

	// The seam transport tells us the residual twist after a full revolution.
	wrap := transport(frames[n-1], frames[0].T)
	net := math.Atan2(
		wrap.R.Cross(frames[0].R).Dot(frames[0].T),
		wrap.R.Dot(frames[0].R),
	)

	for i := 0; i < n; i++ {
		// Subtract the net twist spread evenly; carry is kept so we only remove
		// the closure error rather than the legitimate per-station transport.
		correction := -net * float64(i) / float64(n)
		if correction != 0 {
			frames[i].R = frames[i].R.Rotate(frames[i].T, correction)
			frames[i].U = frames[i].T.Cross(frames[i].R).Norm()
		}
	}
	// Force an exact seam: station n-1 shares the start frame's axes. Its
	// position is already the start point for a properly closed centerline.
	frames[n-1].T = frames[0].T
	frames[n-1].R = frames[0].R
	frames[n-1].U = frames[0].U
	return frames
}
