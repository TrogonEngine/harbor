// Command quaybake converts self-contained Meshy exports for the
// landing. Only the baked meshes and textures ship with the player.
package main

import (
	"context"
	"encoding/json/v2"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"slices"

	"github.com/trogonengine/trogon/content/assets/bake"
	"github.com/trogonengine/trogon/foundation/core/contracts/assets"
)

type model struct {
	name, source string
	size         uint32
}

var models = [...]model{
	{"trike", "Meshy_AI_Weathered_Cargo_Tricycle_20261130_texture.glb", 1024},
	{"freight", "Meshy_AI_Tarpbound_Cargo_20261130_texture.glb", 512},
	{"kegs", "Meshy_AI_Weathered_Kegs_20261201_texture.glb", 512},
	{"bottles", "Meshy_AI_Stacked_Bottle_Crates_20261201_texture.glb", 512},
	{"gull", "gull.glb", 512},
	{"catch", "catch.glb", 512},
	{"scale", "scale.glb", 1024},
	{"ring", "ring.glb", 512},
	{"cat", "cat.glb", 1024},
	{"orange", "orange.glb", 256},
	{"lantern", "lantern.glb", 512},
	{"crabs", "crabs.glb", 1024},
	{"marujo", "marujo.glb", 1024},
	{"bica", "bica.glb", 512},
	{"nata", "nata.glb", 512},
	{"cafeteira", "cafeteira.glb", 1024},
	{"moinho", "moinho.glb", 512},
	{"bule", "bule.glb", 512},
	{"jarra", "jarra.glb", 512},
	{"scooter", "scooter.glb", 1024},
	{"helmet", "helmet.glb", 512},
	{"valise", "valise.glb", 512},
	{"hortensia", "hortensia.glb", 1024},
	{"girassois", "girassois.glb", 1024},
	{"peonias", "peonias.glb", 512},
	{"margaridas", "margaridas.glb", 512},
	{"falena", "falena.glb", 1024},
	{"cattleya", "cattleya.glb", 1024},
	{"pintada", "pintada.glb", 512},
	{"regador", "regador.glb", 512},
	{"cormorant", "cormorant.glb", 1024},
	{"creel", "creel.glb", 512},
	{"pao", "pao.glb", 512},
	{"broa", "broa.glb", 512},
	{"folhados", "folhados.glb", 512},
	{"pera", "pera.glb", 256},
	{"maca", "maca.glb", 256},
	{"abacaxi", "abacaxi.glb", 512},
	{"bananas", "bananas.glb", 512},
	{"uvas", "uvas.glb", 512},
	{"galo", "galo.glb", 512},
	{"gelados", "gelados.glb", 1024},
	{"limoeiro", "limoeiro.glb", 1024},
	{"ramo", "ramo.glb", 1024},
	{"guaimbe", "guaimbe.glb", 1024},
	{"bromelia", "bromelia.glb", 512},
	{"silvestre", "silvestre.glb", 1024},
	{"granito", "granito.glb", 1024},
	{"portada", "portada.glb", 2048},
	{"balcao", "balcao.glb", 2048},
	{"pilastra", "pilastra.glb", 2048},
	{"gradil", "gradil.glb", 2048},
	{"relogio", "relogio.glb", 2048},
	{"gelosia", "gelosia.glb", 2048},
	{"jacaranda", "jacaranda.glb", 2048},
	{"sino", "sino.glb", 1024},
	{"faial", "faial.glb", 2048},
	{"barro", "barro.glb", 1024},
	{"anturio", "anturio.glb", 1024},
	{"maranta", "maranta.glb", 1024},
	{"bastao", "bastao.glb", 1024},
	{"florada", "florada.glb", 512},
	{"folhas", "folhas.glb", 1024},
	{"copa", "copa.glb", 1024},
	{"mangueira", "mangueira.glb", 2048},
	{"ipe", "ipe.glb", 1024},
	{"amendoeira", "amendoeira.glb", 1024},
	{"coqueiro", "coqueiro.glb", 2048},
	{"casquinhas", "casquinhas.glb", 512},
	{"taca", "taca.glb", 512},
	{"bilha", "bilha.glb", 512},
	{"travessa", "travessa.glb", 512},
	{"caravela", "caravela.glb", 1024},
	{"globo", "globo.glb", 1024},
	{"atlas", "atlas.glb", 1024},
	{"escafandro", "escafandro.glb", 1024},
	{"flutuador", "flutuador.glb", 512},
	{"moitao", "moitao.glb", 512},
	{"pargo", "pargo.glb", 1024},
	{"canoa", "canoa.glb", 1024},
	{"costao", "costao.glb", 1024},
	{"leque", "leque.glb", 1024}, {"clusia", "clusia.glb", 1024}, {"salsa", "salsa.glb", 1024},
	{"recife", "recife.glb", 1024}, {"laje", "laje.glb", 1024},
}

func main() {
	src := flag.String("src", ".", "folder with the original Meshy GLBs")
	out := flag.String("out", "../game/art/quay", "baked art folder")
	flag.Parse()
	// The batches of exports can be kept in separate directories.
	names := flag.Args()
	if len(names) == 0 {
		names = []string{"trike", "freight", "kegs", "bottles"}
	}
	for _, name := range names {
		if !slices.ContainsFunc(models[:], func(m model) bool { return m.name == name }) {
			log.Fatalf("unknown model %q", name)
		}
	}
	if err := os.MkdirAll(*out, 0755); err != nil {
		log.Fatal(err)
	}
	for _, m := range models {
		if !slices.Contains(names, m.name) {
			continue
		}
		if err := m.write(*src, *out); err != nil {
			log.Fatalf("%s: %v", m.name, err)
		}
	}
}

func (m model) write(src, out string) error {
	filename := m.source
	data, err := os.ReadFile(filepath.Join(src, filename))
	if err != nil {
		return err
	}
	id := assets.DeriveGUID(assets.GUID{}, assets.KindModel, "harbor/quay/"+m.name)
	settings, err := json.Marshal(bake.GLTFSettings{MaxTextureSize: m.size, Compression: "bc7"})
	if err != nil {
		return err
	}
	in := bake.NewImportContext(filename, id, data, settings, assets.DefaultLimits(), nil)
	if err := (bake.GLTFImporter{}).Import(context.Background(), in); err != nil {
		return err
	}
	// The hillside trees use only the base colour map from Meshy N1.
	files := map[string]string{
		"mesh/0": ".mesh", "image/0/srgb": "-color.tex",
		"image/1/linear": "-mr.tex", "image/2/normal": "-normal.tex",
	}
	if m.name == "canoa" || m.name == "costao" {
		files = map[string]string{"mesh/0": ".mesh", "image/0/srgb": "-color.tex"}
	}
	tree := m.name == "ipe" || m.name == "mangueira" || m.name == "coqueiro" || m.name == "amendoeira"
	if tree {
		files = map[string]string{"mesh/0": ".mesh"}
	}
	if tree || m.name == "florada" {
		if err := m.treeMaps(data, out); err != nil {
			return err
		}
	}
	switch m.name {
	case "anturio", "bastao", "maranta", "ramo", "leque", "clusia", "salsa":
		if err := m.leafMask(data, out); err != nil {
			return err
		}
	}
	// The leaf fan and bare mango crown share their source materials.
	if m.name == "folhas" || m.name == "copa" {
		files = map[string]string{"mesh/0": ".mesh"}
	}
	for _, item := range in.Outputs() {
		suffix, ok := files[item.Name]
		if !ok {
			continue
		}
		if suffix == ".mesh" {
			item.Data, err = shootLevels(m.name, item.Data)
			if err != nil {
				return err
			}
		}
		file := filepath.Join(out, m.name+suffix)
		if err := os.WriteFile(file, item.Data, 0644); err != nil {
			return err
		}
		fmt.Println(file, len(item.Data))
		delete(files, item.Name)
	}
	if len(files) > 0 {
		return fmt.Errorf("missing baked outputs %v", files)
	}
	return nil
}
