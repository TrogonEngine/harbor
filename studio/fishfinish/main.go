// Command fishfinish refines the three Meshy fishmonger exports before
// quaybake. Each piece stays in a single draw with the original materials.
package main

import (
	"bytes"
	"crypto/sha256"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/qmuntal/gltf"
	"github.com/qmuntal/gltf/modeler"
)

// Cut by connected component only after identifying the exact source.
var originals = map[string]string{
	"crabs": "cc779ee01f8e9595afbe8784a7ce7ee404a5ade5104c570c2c919f7e8f80ba37",
	"scale": "06d6feb216b58e0b0f4a8a5fbef2e153e19ac2488b35dd16db3eb8fb0cbcccfb",
	"pargo": "e6337be17a1b0170d5c1b67897b2f489abfc03559758f0aa666cdd6ae3b2a22f",
}

type mesh struct {
	pos, norm [][3]float32
	uv        [][2]float32
	indices   []uint32
}

func main() {
	src := flag.String("src", "", "original Meshy GLB directory")
	out := flag.String("out", "", "directory for the three finished GLBs")
	flag.Parse()
	if *src == "" || *out == "" {
		flag.Usage()
		os.Exit(2)
	}
	if err := os.MkdirAll(*out, 0755); err != nil {
		log.Fatal(err)
	}
	from, err := os.Stat(*src)
	if err != nil {
		log.Fatal(err)
	}
	to, err := os.Stat(*out)
	if err != nil {
		log.Fatal(err)
	}
	if os.SameFile(from, to) {
		log.Fatal("Choose a separate output directory")
	}
	for _, name := range []string{"crabs", "scale", "pargo"} {
		if err := finish(name, filepath.Join(*src, name+".glb"), filepath.Join(*out, name+".glb")); err != nil {
			log.Fatal(err)
		}
	}
}

func finish(name, src, out string) error {
	b, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	if fmt.Sprintf("%x", sha256.Sum256(b)) != originals[name] {
		return fmt.Errorf("unexpected source for %s", name)
	}
	d := new(gltf.Document)
	if err := gltf.NewDecoder(bytes.NewReader(b)).Decode(d); err != nil {
		return err
	}
	a := d.Accessors
	var input mesh
	if input.pos, err = modeler.ReadPosition(d, a[0], nil); err != nil {
		return err
	}
	if input.uv, err = modeler.ReadTextureCoord(d, a[1], nil); err != nil {
		return err
	}
	if input.norm, err = modeler.ReadNormal(d, a[2], nil); err != nil {
		return err
	}
	if input.indices, err = modeler.ReadIndices(d, a[3], nil); err != nil {
		return err
	}
	stock := prepare(name, input)
	base := len(stock.indices) / 3
	switch name {
	case "scale":
		stock.dial()
	case "pargo":
		stock.ice()
	case "crabs":
		stock.crabs()
	}
	fmt.Printf("%s   %d original triangles, %d retained, %d finished\n", name, len(input.indices)/3, base, len(stock.indices)/3)
	if err := stock.check(); err != nil {
		return err
	}
	// Keep the node transform, double-sided material and sampler settings.
	dst := *d
	dst.Asset.Generator = "Harbor fishfinish / Meshy"
	dst.Buffers = nil
	dst.BufferViews = nil
	dst.Accessors = nil
	dst.Images = nil
	p := dst.Meshes[0].Primitives[0]
	p.Indices = gltf.Index(modeler.WriteIndices(&dst, stock.indices))
	p.Attributes["POSITION"] = modeler.WritePosition(&dst, stock.pos)
	p.Attributes["NORMAL"] = modeler.WriteNormal(&dst, stock.norm)
	p.Attributes["TEXCOORD_0"] = modeler.WriteTextureCoord(&dst, stock.uv)
	for i, img := range d.Images {
		data, err := modeler.ReadBufferView(d, d.BufferViews[*img.BufferView])
		if err != nil {
			return err
		}
		atlas, err := pack(name, i, data)
		if err != nil {
			return err
		}
		if _, err = modeler.WriteImage(&dst, name, "image/png", atlas); err != nil {
			return err
		}
	}
	return gltf.SaveBinary(&dst, out)
}

// Weld positions for connectivity only. Each UV island keeps its vertices.
func roots(m mesh) []int {
	parent := make([]int, len(m.pos))
	same := make(map[[3]float32]int)
	for i, x := range m.pos {
		if k, ok := same[x]; ok {
			parent[i] = k
		} else {
			parent[i] = i
			same[x] = i
		}
	}
	find := func(i int) int {
		for parent[i] != i {
			parent[i] = parent[parent[i]]
			i = parent[i]
		}
		return i
	}
	for i := 0; i < len(m.indices); i += 3 {
		root := find(int(m.indices[i]))
		for _, k := range m.indices[i+1 : i+3] {
			parent[find(int(k))] = root
		}
	}
	for i := range parent {
		parent[i] = find(i)
	}
	return parent
}

// Original atlas on the left, custom material patches on the right. The
// wooden crate and the scale housing retain their UV seams and smoothing.
func prepare(name string, src mesh) mesh {
	group := roots(src)
	faces := map[int]int{}
	for i := 0; i < len(src.indices); i += 3 {
		faces[group[src.indices[i]]]++
	}
	var dst mesh
	remap := map[uint32]uint32{}
	for _, i := range src.indices {
		size := faces[group[i]]
		if (name == "crabs" && size > 2000) || (name == "scale" && (size == 374 || size == 112 || size == 50 || size == 12)) {
			continue
		}
		k, ok := remap[i]
		if !ok {
			p, n, t := src.pos[i], src.norm[i], src.uv[i]
			if name == "pargo" {
				t[0] *= .75
				if size == 30 { // Ice under the fish
					t = iceUV(float64(p[0]), float64(p[2]))
				} else if size != 242 {
					p, n = layFish(size, p, n)
				}
			} else {
				t[0] *= .5
			}
			k = dst.vertex(v3(p), v3(n), t)
			remap[i] = k
		}
		dst.indices = append(dst.indices, k)
	}
	return dst
}
