package renderer

import (
	"taa/internal/mathutil"
	"taa/internal/scene"
)

const skyDepth = 1e4

func Render(current, previous scene.Scene, width, height int, jitterX, jitterY float64) Buffer {
	buf := NewBuffer(width, height)
	invWidth := 1 / float64(width)
	invHeight := 1 / float64(height)

	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			idx := buf.Index(x, y)
			center := mathutil.Vec2{
				X: (float64(x) + 0.5) * invWidth,
				Y: (float64(y) + 0.5) * invHeight,
			}
			sampleUV := mathutil.Vec2{
				X: center.X + jitterX*invWidth,
				Y: center.Y + jitterY*invHeight,
			}
			ray := current.Camera.Ray(sampleUV)
			hit, ok := current.Intersect(ray)

			var color, normal mathutil.Vec3
			var depth, prevDepth float64
			var prevWorld mathutil.Vec3
			var objectID int32 = -1
			if ok {
				color = current.Shade(hit)
				normal = hit.Normal
				depth = current.Camera.ViewDepth(hit.Point)
				prevWorld = current.PreviousWorld(hit, previous)
				prevDepth = previous.Camera.ViewDepth(prevWorld)
				objectID = int32(hit.ObjectID)
			} else {
				color = current.Sky(ray.Direction)
				normal = mathutil.Vec3{}
				depth = skyDepth
				prevWorld = previous.Camera.Position.Add(ray.Direction.Mul(skyDepth))
				prevDepth = skyDepth
			}

			prevUV, visible := previous.Camera.Project(prevWorld)
			motion := mathutil.Vec2{X: 1e6, Y: 1e6}
			if visible {
				motion = mathutil.Vec2{
					X: (prevUV.X - sampleUV.X) * float64(width),
					Y: (prevUV.Y - sampleUV.Y) * float64(height),
				}
			}

			buf.Color[idx] = color
			buf.Normal[idx] = normal
			buf.Depth[idx] = float32(depth)
			buf.PrevDepth[idx] = float32(prevDepth)
			buf.Motion[idx] = motion
			buf.ObjectID[idx] = objectID
		}
	}
	return buf
}
