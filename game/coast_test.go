package game

import (
	"testing"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
	"github.com/trogonengine/trogon/foundation/core/contracts/weather"
)

func TestCoastalRange(t *testing.T) {
	var s harbor
	for _, coast := range s.islands() {
		stride := coast.Format.Floats()
		if len(coast.Indices) == 0 || len(coast.Vertices)%stride != 0 {
			t.Fatal("empty or truncated coast")
		}
		for _, k := range coast.Indices {
			if int(k) >= len(coast.Vertices)/stride {
				t.Fatal("invalid terrain triangle")
			}
		}
		for i := 0; i < len(coast.Vertices); i += stride {
			v := coast.Vertices[i:]
			n := vec(v[3:6])
			if !(mgl32.Abs(n.Len()-1) < 1e-4 && n[1] > 0) {
				t.Fatal("terrain normal", n)
			}
		}
	}
	for _, p := range []vec{{-29, 0, -60}, {37, 0, -66}, {46, 0, -130}, {-26, 0, 42}, {37, 0, 17}, {-45, 0, 122}} {
		if s.seabed(p[0], p[2]) < 7 {
			t.Fatal("missing ridge", p)
		}
	}
	for _, p := range []vec{{1.68, 0, -31}, {-7.08, 0, -47}, {0, 0, -60}} {
		if s.seabed(p[0], p[2]) > seaLevel-2 {
			t.Fatal("blocked channel", p)
		}
	}
	if s.seabed(16.8, -56.2) <= seaLevel {
		t.Fatal("lighthouse is off the rocky point")
	}
}

func TestCoastalForest(t *testing.T) {
	var s harbor
	s.islands()
	total := 0
	var west [3]int
	for i, a := range s.shelves {
		parts := a.forest()
		if a.step > .3 {
			if len(parts) != 0 {
				t.Fatal("distant ridge has subpixel foliage")
			}
			continue
		}
		wood, leaves, grass, triangles := 0, 0, 0, 0
		for _, m := range parts {
			stride := m.Format.Floats()
			if len(m.Indices) == 0 || len(m.Vertices) == 0 || len(m.Vertices)%stride != 0 || len(m.Indices)%3 != 0 {
				t.Fatal("missing or incomplete forest", i)
			}
			for _, idx := range m.Indices {
				if int(idx) >= len(m.Vertices)/stride {
					t.Fatal("invalid forest triangle", i, idx)
				}
			}
			triangles += len(m.Indices) / 3
			x0, z0 := m.Vertices[0], m.Vertices[2]
			x1, z1 := x0, z0
			for j := 0; j < len(m.Vertices); j += stride {
				v := m.Vertices[j:]
				x0, x1 = min(x0, v[0]), max(x1, v[0])
				z0, z1 = min(z0, v[2]), max(z1, v[2])
				n, tangent := vec(v[3:6]), vec(v[8:11])
				if !(mgl32.Abs(n.Len()-1) < 1e-4 && mgl32.Abs(tangent.Len()-1) < 1e-4 && mgl32.Abs(n.Dot(tangent)) < 1e-4) {
					t.Fatal("invalid frame", i, n, tangent)
				}
				switch {
				case v[7] >= 0 && v[7] < 1.0/32:
					wood++
				case v[7] >= leafBase*.5 && v[7] <= .5 && v[6] >= 0 && v[6] <= 1:
					grass++
					if v[7] == leafBase*.5 && v[1] > a.heightAt(v[0], v[2]+coastZ) {
						t.Fatal("grass above ground", v[:3])
					}
				case v[7] >= .5+leafBase*.5 && v[7] <= 1 && v[6] >= 0 && v[6] <= 1:
					leaves++
				default:
					t.Fatal("invalid forest UV", v[6:8])
				}
			}
			// Permit crowns to extend beyond their roots' cell, but
			// keep the bounds small enough to cull opposite slopes.
			if max(x1-x0, z1-z0) > groveCellSize+8 {
				t.Fatal("oversized grove", i, x1-x0, z1-z0)
			}
		}
		if a.acrossBay() && grass > 0 || !a.acrossBay() && grass == 0 {
			t.Fatal("unexpected ground cover layer", i, grass)
		}
		var counts [3]int
		check := func(species int) func(vec, float32) {
			return func(root vec, h float32) {
				counts[species]++
				x, z := root[0], root[2]+coastZ
				if x >= -36 && x < -18 && z >= 4 && z < 22 {
					west[species]++
				}
				if x > -21 && x < 21 && z > 18 && z < 48 {
					t.Fatal("plant in the square", root)
				}
				if h <= 0 || root[1] <= seaLevel || mgl32.Abs(root[1]+.15-s.seabed(x, z)) > .002 {
					t.Fatal("submerged or floating plant", root)
				}
				if (x-16.8)*(x-16.8)+(z+56.2)*(z+56.2) < 10 {
					t.Fatal("plant in lighthouse clearing", root)
				}
			}
		}
		a.plantSites(check(0), check(1), check(2))
		if wood == 0 || leaves == 0 || min(counts[0], counts[1], counts[2]) == 0 {
			t.Fatal("missing growth layer", i, counts)
		}
		t.Logf("shelf %d: birches %d, firs %d, shrubs %d, triangles %d, cells %d, grass clumps %d", i, counts[0], counts[1], counts[2], triangles, len(parts), grass/12)
		total += triangles
	}
	// Keep the 18 m square behind the ice cream cart layered, with
	// a denser understory than the original 99 widely spaced bushes.
	t.Logf("west slope (18 m x 18 m): %d birches, %d firs, %d shrubs", west[0], west[1], west[2])
	if west[0] < 3 || west[1] < 14 || west[2] < 135 {
		t.Fatal("sparse growth behind the promenade", west)
	}
	t.Logf("forest triangles %d", total)
	if total > 180000 {
		t.Fatalf("forest triangle budget exceeded: %d", total)
	}
}

func TestGroveTexture(t *testing.T) {
	n, p := grovePixels()
	if len(p) != n*n*4 {
		t.Fatal("truncated grove texture")
	}
	tile := n / 2
	var solid [4]int
	for y := range n {
		for x := range n {
			a := p[(y*n+x)*4+3]
			if y < tile/16 && a != 255 {
				t.Fatal("transparent trunk")
			}
			if y < tile/16 || a == 0 {
				continue
			}
			i, j := x%tile, y%tile
			if i == 0 || i == tile-1 || j < int(float32(tile)*leafBase) || j == tile-1 {
				t.Fatal("clipped silhouette", x, y)
			}
			solid[(y/tile)*2+x/tile]++
		}
	}
	t.Logf("coverage in each tile: %v", solid)
	for _, count := range solid {
		if count < tile*tile/7 || count > tile*tile*3/4 {
			t.Fatal("unexpected plant coverage", count)
		}
	}
}

func TestMooredBoat(t *testing.T) {
	b := boatPose{mooring: mooring{1, 3, 1, -31}, center: vec{1, seaLevel, -31}, along: vec{1, 0, 0}, across: vec{0, 0, 1}}
	parts := []gfx.Instance{{Transform: mgl32.Ident4()}, {Transform: mgl32.Translate3D(b.x, seaLevel, b.z)}, {Transform: mgl32.Translate3D(b.x, seaLevel+5, b.z)}}
	b.float(parts, func(x, z float32) (float32, bool) { return .21 + .1*(x-b.x) - .03*(z-b.z), true })
	base := parts[1].Transform.Col(3).Vec3()
	mast := parts[2].Transform.Col(3).Vec3().Sub(base)
	if parts[0].Transform != mgl32.Ident4() || mgl32.Abs(base[1]-.21) > 1e-4 || mgl32.Abs(mast.Len()-5) > 1e-4 || mast.Normalize().Dot(vec{-.1, 1, .03}.Normalize()) < .99999 {
		t.Fatal("incorrect rigid hull pose", base, mast)
	}
}

func TestPromenadeMeshes(t *testing.T) {
	trunk, rim, line := palmTrunk(), treeSurround(), hangingLine()
	for _, m := range []*gfx.MeshData{
		bougainvillea(), ribbonPlant(), pothos(), hangingPothos(), monstera(), terracottaPot(false), terracottaPot(true),
		trunk, rim, line, palmBed(), fallenLeaves(), fernSpray(), lineCoil(), coastalRock(), mastPennant(), sailcloth(mainCut), sailcloth(jibCut),
		hullMesh(), hullTrim(), boatDeck(), cabinRoof(),
		lanternGuard(), bentwood(), awningCanvas(0), awningCanvas(1), shopGables(), ridgeTiles(), eaveTiles(), chapelPlinth(), chapelFrieze(),
		doorMouldings(), portalMetal(), portalStone(), strelitzia(),
		windowStone(), shutterRails(), stoneCorner(), stringCourse(), roofPediment(), atticVent(), galleryTimber(), upperLintel(), wallHook(), glazedPanel(18, 12),
		towerBell(), belfryArch(), towerCap(), stairStone(), stairRisers(), stairRail(),
		kerbStone(), stormGrate(), shutterSlats(),
		curtains(true), curtains(false), ironwork(), trough(), windowSash(),
		doorCasing(), panelDoor(), doorBeads(), fanlightArch(), fanlightBars(),
		threshold(), frostedFanlight(), displayFrame(true), displayFrame(false), displaySill(), displayCorners(),
	} {
		stride := m.Format.Floats()
		if len(m.Indices) == 0 || len(m.Indices)%3 != 0 || len(m.Vertices)%stride != 0 {
			t.Fatal("empty or truncated mesh", m.Label)
		}
		for i := 0; i < len(m.Vertices); i += stride {
			v := m.Vertices[i:]
			normal, tangent := vec(v[3:6]), vec(v[8:11])
			if !(mgl32.Abs(normal.Len()-1) < 1e-4 && mgl32.Abs(tangent.Len()-1) < 1e-4 && mgl32.Abs(normal.Dot(tangent)) < 1e-4) {
				t.Fatal(m.Label, "invalid surface basis", normal, tangent)
			}
			r := mgl32.Vec2{v[0], v[2]}.Len()
			if m == rim && r > bedRadius+.0001 {
				t.Fatal("mesh extends beyond planter collision radius", r)
			}
			if m == trunk && (r >= .24 || v[1] < .1 && r < .18 || v[1] > 6 && r > .14) {
				t.Fatal("trunk lost taper or clearance", r, v[1])
			}
		}
		point := func(index uint32) vec {
			start := int(index) * stride
			return vec(m.Vertices[start : start+3])
		}
		for i := 0; i < len(m.Indices); i += 3 {
			k := m.Indices[i:]
			a, b, c := point(k[0]), point(k[1]), point(k[2])
			if !(b.Sub(a).Cross(c.Sub(a)).LenSqr() > 1e-15) {
				t.Fatal("degenerate triangle", m.Label, i/3)
			}
		}
	}
}

func TestQuayRopes(t *testing.T) {
	h := harbor{line: 1}
	h.quay()
	line := hangingLine()
	count := 0
	for _, obj := range h.objects {
		if obj.Mesh != h.line {
			continue
		}
		count++
		low := float32(1)
		var ends [2]bool
		for i := 0; i < len(line.Vertices); i += line.Format.Floats() {
			p := obj.Transform.Mul4x1(vec(line.Vertices[i : i+3]).Vec4(1))
			x := mgl32.Abs(p[0])
			low = min(low, p[1])
			if x < postSpacing-.03 || mgl32.Abs(p[2]-postZ) > .026 {
				t.Fatal("rope enters the central landing", p)
			}
			for j := range ends {
				if mgl32.Abs(x-postSpacing*float32(j+1)) < .026 && p[1] > .46 && p[1] < .662 {
					ends[j] = true
				}
			}
		}
		if !ends[0] || !ends[1] || low < .18 || low > .29 {
			t.Fatal("rope detached or incorrect sag", ends, low)
		}
	}
	if count != 2 {
		t.Fatal("missing side rope", count)
	}
}

func TestBoatWaterline(t *testing.T) {
	var h harbor
	h.waterfront()
	boats := h.fleet(weather.Wind{Seconds: 3})
	for _, b := range boats {
		edge := func(axis vec, d float32) float32 {
			p := b.center.Add(axis.Mul(d))
			return boats.waterline(p[0], p[2])
		}
		if edge(b.across, 0) >= 0 || edge(b.across, 2) < .6 {
			t.Fatal("waterline inside or outside hull", b)
		}
		if mgl32.Abs(edge(b.along, hullHalf*waterScale)) > .001 || mgl32.Abs(edge(b.across, hullBeam*waterScale)) > .001 {
			t.Fatal("foam missed bow or beam", b)
		}
		for _, side := range []float32{-1, 1} {
			for i := -15; i <= 15; i++ {
				section := hullPoint(float32(i)/16, 0, side)
				probe := func(offset float32) float32 {
					p := b.center.Add(b.along.Mul(section[0])).Add(b.across.Mul(section[2] + side*offset))
					return boats.waterline(p[0], p[2])
				}
				if section[1] != seaLevel || mgl32.Abs(probe(0)) > .001 || probe(-.04) >= 0 || probe(.04) <= 0 {
					t.Fatalf("waterline separated from plank at station %d, side %v", i, side)
				}
			}
		}
	}
}

func TestStreetDetail(t *testing.T) {
	for _, m := range []*gfx.MeshData{bougainvillea(), ribbonPlant(), pothos(), hangingPothos(), monstera(), windowSash(), kerbStone(), stormGrate(), treeSurround(), palmBed(), fallenLeaves(), trough(), curtains(false), curtains(true)} {
		if len(m.LODs) != 1 {
			t.Fatal("missing distant mesh", m.Label)
		}
		lod := m.LODs[0]
		t.Logf("%s %d / %d, error %.5f", m.Label, len(lod.Indices)/3, len(m.Indices)/3, lod.Error)
		if !(lod.Error > 0 && lod.Error < .04) || len(lod.Indices) == 0 || len(lod.Indices) >= len(m.Indices) || len(lod.Indices)%3 != 0 {
			t.Fatal("invalid coarse level", m.Label)
		}
		for _, index := range lod.Indices {
			if int(index) >= len(m.Vertices)/m.Format.Floats() {
				t.Fatal("coarse index out of bounds", m.Label)
			}
		}
	}
}

func TestPatchDetailError(t *testing.T) {
	m := &gfx.MeshData{Format: gfx.MeshPosNormalUVTangentUV1Color}
	// Two panels with different displacements. The coarse mesh shares
	// the original corners but must account for the larger central rise.
	for i, h := range []float32{.015, .003} {
		coloredPatch(m, 2, 2, func(u, v float32) (vec, vec) {
			return vec{float32(i) + u, v, 16 * h * u * (1 - u) * v * (1 - v)}, white
		})
	}
	lod := m.LODs[0]
	if mgl32.Abs(lod.Error-.015) > 1e-6 || len(lod.Indices) != 12 {
		t.Fatal("lost patch detail bound", lod)
	}
	for i, k := range lod.Indices {
		if int(k)/9 != i/6 {
			t.Fatal("index crossed into another panel", k)
		}
	}
}
