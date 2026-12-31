// Command fruitfinish joins the split corners of flat-shaded Meshy exports
// before quaybake. The game's simplifier locks seams, so leaving every face
// detached would keep all the original triangles even at a distance.
package main

import (
	"bytes"
	"flag"
	"fmt"
	"log"
	"math"
	"os"
	"path/filepath"

	"github.com/go-gl/mathgl/mgl64"
	"github.com/qmuntal/gltf"
	"github.com/qmuntal/gltf/modeler"
)

type point = [3]float32
type uv = [2]float32
type vec = mgl64.Vec3
type mesh struct {
	positions, normals []point
	tex                []uv
	indices            []uint32
}

func vector(p point) vec { return vec{float64(p[0]), float64(p[1]), float64(p[2])} }

// Use the first normal in a cluster as the crease reference so a series of
// small turns can't weld the front of a leaf to its back. UV borders keep
// their independent vertices but share the angle-weighted smooth normal.
func smooth(m mesh) mesh {
	type group struct{ reference, total vec }
	type corner struct {
		g *group
		t uv
	}
	byPosition := map[point][]*group{}
	used := map[corner]uint32{}
	var normals []*group
	var out mesh
	for i, k := range m.indices {
		p := m.positions[k]
		normal := vector(m.normals[k])
		var chosen *group
		best := .50
		for _, g := range byPosition[p] {
			if dot := normal.Dot(g.reference); dot > best {
				chosen, best = g, dot
			}
		}
		if chosen == nil {
			chosen = &group{reference: normal}
			byPosition[p] = append(byPosition[p], chosen)
		}
		// Corner angles make the smooth result insensitive to quad diagonals.
		base := i - i%3
		a := vector(m.positions[m.indices[base+(i+1)%3]]).Sub(vector(p))
		b := vector(m.positions[m.indices[base+(i+2)%3]]).Sub(vector(p))
		angle := math.Atan2(a.Cross(b).Len(), a.Dot(b))
		chosen.total = chosen.total.Add(normal.Mul(angle))
		c := corner{chosen, m.tex[k]}
		idx, ok := used[c]
		if !ok {
			idx = uint32(len(out.positions))
			used[c] = idx
			out.positions = append(out.positions, p)
			out.tex = append(out.tex, c.t)
			normals = append(normals, chosen)
		}
		out.indices = append(out.indices, idx)
	}
	for _, g := range normals {
		n := g.reference
		if g.total.Len() > 0 {
			n = g.total.Normalize()
		}
		out.normals = append(out.normals, point{float32(n[0]), float32(n[1]), float32(n[2])})
	}
	return out
}

func readMesh(src string) (d gltf.Document, input mesh, err error) {
	b, err := os.ReadFile(src)
	if err != nil {
		return d, input, err
	}

	if err = gltf.NewDecoder(bytes.NewReader(b)).Decode(&d); err != nil {
		return d, input, err
	}
	if len(d.Meshes) != 1 || len(d.Meshes[0].Primitives) != 1 || (len(d.Images) != 1 && len(d.Images) != 3) {
		return d, input, fmt.Errorf("expected a single Meshy mesh with one or three maps in %s", src)
	}
	p := d.Meshes[0].Primitives[0]
	if p.Indices == nil || len(p.Attributes) != 3 || p.Mode != gltf.PrimitiveTriangles {
		return d, input, fmt.Errorf("unexpected primitive in %s", src)
	}

	attrs := p.Attributes
	if input.positions, err = modeler.ReadPosition(&d, d.Accessors[attrs["POSITION"]], nil); err != nil {
		return d, input, err
	}
	if input.normals, err = modeler.ReadNormal(&d, d.Accessors[attrs["NORMAL"]], nil); err != nil {
		return d, input, err
	}
	if input.tex, err = modeler.ReadTextureCoord(&d, d.Accessors[attrs["TEXCOORD_0"]], nil); err != nil {
		return d, input, err
	}
	if input.indices, err = modeler.ReadIndices(&d, d.Accessors[*p.Indices], nil); err != nil {
		return d, input, err
	}
	if len(input.indices)%3 != 0 || len(input.normals) != len(input.positions) || len(input.tex) != len(input.positions) {
		return d, input, fmt.Errorf("inconsistent mesh in %s", src)
	}
	for _, i := range input.indices {
		if int(i) >= len(input.positions) {
			return d, input, fmt.Errorf("index out of bounds in %s", src)
		}
	}
	return d, input, nil
}

func finish(src, out string) error {
	d, input, err := readMesh(src)
	if err != nil {
		return err
	}
	p := d.Meshes[0].Primitives[0]
	attrs := p.Attributes
	m := smooth(input)
	if filepath.Base(src) == "anturio.glb" {
		if err := openAnthurium(&m); err != nil {
			return err
		}
	}
	if file := filepath.Base(out); file == "copa.glb" || file == "folhas.glb" {
		if err := branchParts(&m, file == "folhas.glb"); err != nil {
			return err
		}
	}
	if filepath.Base(src) == "mangueira.glb" {
		spreadMango(m)
	}
	var treeMap []byte
	if name := filepath.Base(src); name == "coqueiro.glb" || name == "amendoeira.glb" {
		treeMap, err = coastalMap(&m, &d, name == "coqueiro.glb", filepath.Dir(src))
		if err != nil {
			return err
		}
	}
	if filepath.Base(src) == "mangueira.glb" || filepath.Base(src) == "ipe.glb" {
		treeMap, err = finishTree(&m, &d, filepath.Dir(src), filepath.Base(src) == "mangueira.glb", filepath.Base(out) == "copa.glb")
		if err != nil {
			return err
		}
	}
	fmt.Printf("%s   %d -> %d vertices, %d triangles\n", filepath.Base(out), len(input.positions), len(m.positions), len(m.indices)/3)
	dst := d
	dst.Asset.Generator = "Harbor fruitfinish / Meshy"
	dst.Buffers = nil
	dst.BufferViews = nil
	dst.Accessors = nil
	dst.Images = nil
	p.Indices = gltf.Index(modeler.WriteIndices(&dst, m.indices))
	attrs["POSITION"] = modeler.WritePosition(&dst, m.positions)
	attrs["NORMAL"] = modeler.WriteNormal(&dst, m.normals)
	attrs["TEXCOORD_0"] = modeler.WriteTextureCoord(&dst, m.tex)
	for _, im := range d.Images {
		if im.BufferView == nil {
			return fmt.Errorf("external image in %s", src)
		}
		data, err := modeler.ReadBufferView(&d, d.BufferViews[*im.BufferView])
		if err != nil {
			return err
		}
		if treeMap != nil {
			data = treeMap
		}
		if _, err = modeler.WriteImage(&dst, im.Name, im.MimeType, bytes.NewReader(data)); err != nil {
			return err
		}
	}
	return gltf.SaveBinary(&dst, out)
}

func main() {
	src := flag.String("src", "", "original Meshy GLBs")
	out := flag.String("out", "", "finished GLBs")
	flag.Parse()
	if *src == "" || *out == "" {
		flag.Usage()
		os.Exit(2)
	}
	if err := os.MkdirAll(*out, 0755); err != nil {
		log.Fatal(err)
	}
	a, err := os.Stat(*src)
	if err != nil {
		log.Fatal(err)
	}
	b, err := os.Stat(*out)
	if err != nil {
		log.Fatal(err)
	}
	if os.SameFile(a, b) {
		log.Fatal("choose a separate output folder")
	}
	names := flag.Args()
	if len(names) == 0 {
		names = []string{"abacaxi.glb", "bananas.glb", "uvas.glb"}
	}
	for _, name := range names {
		if filepath.Base(name) != name || filepath.Ext(name) != ".glb" {
			log.Fatalf("expected a GLB filename, got %q", name)
		}
		original := name
		switch name {
		case "copa.glb":
			original = "mangueira.glb"
		case "folhas.glb":
			original = "ramo.glb"
		}
		if err := finish(filepath.Join(*src, original), filepath.Join(*out, name)); err != nil {
			log.Fatal(err)
		}
	}
}
