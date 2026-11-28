package road

import (
	"bufio"
	"io"
	"strconv"
)

// WriteOBJ writes the solid as a Wavefront OBJ. Positions, planar UVs and
// averaged normals are each emitted once; faces reference all three indices.
func WriteOBJ(w io.Writer, mesh *RoadMesh) error {
	b := bufio.NewWriter(w)
	defer b.Flush()

	writeLine := func(s string) { b.WriteString(s); b.WriteByte('\n') }
	writeLine("# roadgen solid road mesh")
	writeLine("# stations=" + strconv.Itoa(len(mesh.Frames)) +
		" profile=" + strconv.Itoa(len(mesh.Profile)) +
		" closed=" + strconv.FormatBool(mesh.Closed))

	for _, p := range mesh.Vertices {
		writeLine("v " + f(p.X) + " " + f(p.Y) + " " + f(p.Z))
	}
	for _, uv := range mesh.UVs {
		writeLine("vt " + f(uv[0]) + " " + f(uv[1]))
	}
	for _, n := range mesh.Normals {
		writeLine("vn " + f(n.X) + " " + f(n.Y) + " " + f(n.Z))
	}
	writeLine("g road")
	for _, t := range mesh.Tris {
		// OBJ indices are 1-based and position/uv/normal stay in lockstep.
		parts := "f"
		for _, idx := range t {
			k := strconv.Itoa(idx + 1)
			parts += " " + k + "/" + k + "/" + k
		}
		writeLine(parts)
	}
	return b.Flush()
}

func f(v float64) string { return strconv.FormatFloat(v, 'f', 4, 64) }
