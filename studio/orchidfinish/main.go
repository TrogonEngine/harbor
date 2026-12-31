// Command orchidfinish replaces the fused flowers on the three Meshy orchids
// before quaybake. Keep the source pots, roots, foliage and PBR maps together
// with the new petals in a single textured primitive per plant.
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

// The pruning planes and the stem anchors belong to these exact exports.
var originals = map[string]string{
	"falena":   "d200330fc7950461fedc7dc3daecb9b3630871f774d3f8b8ecc7bfc4e9436c88",
	"pintada":  "987c2c3e75a94ccbd363ec8a92fab111706dad99e68a13ddd2f5fdea34007e65",
	"cattleya": "af3495319304dd98b5cfc875c60ca424db43b4e1c807a87fb2711459898a3ec6",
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
	for _, name := range []string{"falena", "pintada", "cattleya"} {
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
	plant := prune(name, input)
	base := len(plant.indices) / 3
	plant.bloom(name)
	fmt.Printf("%s   %d original triangles, %d retained, %d finished\n", name, len(input.indices)/3, base, len(plant.indices)/3)
	if err := plant.check(); err != nil {
		return err
	}
	// Keep the node transform, double-sided material and sampler settings.
	dst := *d
	dst.Asset.Generator = "Harbor orchidfinish / Meshy"
	dst.Buffers = nil
	dst.BufferViews = nil
	dst.Accessors = nil
	dst.Images = nil
	p := dst.Meshes[0].Primitives[0]
	p.Indices = gltf.Index(modeler.WriteIndices(&dst, plant.indices))
	p.Attributes["POSITION"] = modeler.WritePosition(&dst, plant.pos)
	p.Attributes["NORMAL"] = modeler.WriteNormal(&dst, plant.norm)
	p.Attributes["TEXCOORD_0"] = modeler.WriteTextureCoord(&dst, plant.uv)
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

func prune(name string, m mesh) mesh {
	remove := make([]bool, len(m.pos))
	if name == "cattleya" {
		// The bud is the only suspended island above the blooms on the right.
		group := roots(m)
		type bounds struct{ low, left, front float32 }
		boxes := map[int]bounds{}
		for i, p := range m.pos {
			b, ok := boxes[group[i]]
			if !ok {
				b = bounds{1, 1, -1}
			}
			boxes[group[i]] = bounds{min(b.low, p[1]), min(b.left, p[0]), max(b.front, p[2])}
		}
		for i, p := range m.pos {
			b := boxes[group[i]]
			bud := b.low > .35 && b.left > .08 && b.front < .119
			// One lateral bloom is fused to the stalk. Cut it just above the fork.
			fused := b.low < .25 && b.left > .04 && b.front > .20
			remove[i] = (b.low > .33 && !bud) || (fused && (p[1] > .375 || p[2] > .09))
		}
	} else {
		cut := float32(.32)
		if name == "pintada" {
			cut = .284
		}
		for i, p := range m.pos {
			remove[i] = p[1] > cut
		}
	}
	var result mesh
	mapped := map[uint32]uint32{}
	for i := 0; i < len(m.indices); i += 3 {
		tri := m.indices[i : i+3]
		if remove[tri[0]] || remove[tri[1]] || remove[tri[2]] {
			continue
		}
		for _, k := range tri {
			idx, ok := mapped[k]
			if !ok {
				idx = uint32(len(result.pos))
				mapped[k] = idx
				result.pos = append(result.pos, m.pos[k])
				result.norm = append(result.norm, m.norm[k])
				uv := m.uv[k]
				uv[0] *= .75
				result.uv = append(result.uv, uv)
			}
			result.indices = append(result.indices, idx)
		}
	}
	return result
}
