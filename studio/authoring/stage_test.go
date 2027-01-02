package authoring

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
	"uuid"

	harborstage "github.com/trogonengine/harbor/stage"
	"github.com/trogonengine/trogon/foundation/core"
	"github.com/trogonengine/trogon/foundation/core/contracts/gfx"
	"github.com/trogonengine/trogon/foundation/core/contracts/world"
	"github.com/trogonengine/trogon/foundation/core/gameplay"
	"github.com/trogonengine/trogon/foundation/core/store"
	"github.com/trogonengine/trogon/tools/editor/workspace/document"
	"github.com/trogonengine/trogon/tools/editor/workspace/project"
	"github.com/trogonengine/trogon/tools/editor/workspace/project/module"
)

func TestStageRoundTrip(t *testing.T) {
	root := t.TempDir()
	const scene = "scenes/harbor.scene"
	if err := os.Mkdir(filepath.Join(root, "scenes"), 0700); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{scene, scene + ".meta", "trogon.project.json"} {
		b, err := os.ReadFile(filepath.Join("../../project", name))
		if err != nil {
			t.Fatal(err)
		}
		if err = os.WriteFile(filepath.Join(root, name), b, 0600); err != nil {
			t.Fatal(err)
		}
	}
	app := core.NewApp(store.NewPlugin(), Plugin{}, gameplay.Plugin{}, stageLights{})
	if err := app.Start(); err != nil {
		t.Fatal(err)
	}
	defer app.Shutdown()
	sc, err := project.Open(app, root, scene, document.Recovery{})
	if err != nil {
		t.Fatal(err)
	}
	f, err := project.ReadSettings(root)
	if err != nil {
		t.Fatal(err)
	}
	f.Values.Modules["harbor.sky"] = []byte(`{"weather":"rain","minute":750}`)
	f.Values.Platforms = map[string]module.Values{
		"windows": {
			"harbor.coast": []byte(`{"reflection":512,"ripples":false}`),
			"harbor.shot":  []byte(`{"quality":"low","adaptive":false,"gi":false,"puddles":25}`),
		},
	}
	if err = f.Save(f.Values); err != nil {
		t.Fatal(err)
	}
	doc := sc.Document
	pos := [3]float32{6.4, 0, 2.2}
	if err = doc.Edit("Move Padaria", core.SetField(slot(11), world.TransformComponentID, 1, core.Vec3Value(pos))); err != nil {
		t.Fatal(err)
	}
	// Save the same components created by Studio's interactive light preset.
	ids := []uuid.UUID{slot(6)}
	items, err := doc.Capture(ids)
	if err != nil {
		t.Fatal(err)
	}
	graph, err := gameplay.Encode([]gameplay.Node{{Op: gameplay.Interact, Next: 2}, {Op: gameplay.Light, Value: 2}})
	if err != nil {
		t.Fatal(err)
	}
	st, _ := world.StoreOf(doc.World())
	light, _ := st.Types().ByID(gfx.SceneLightComponentID)
	program, _ := st.Types().ByID(gameplay.GraphComponentID)
	items[0].Components = append(items[0].Components, world.SceneComponent{Name: light.Name(), Fields: []world.SceneField{}}, world.SceneComponent{Name: program.Name(), Fields: []world.SceneField{{ID: 1, Value: core.ArrayValue(graph)}}})
	if err = doc.Replace("Set fixture graph", ids, items); err != nil {
		t.Fatal(err)
	}
	live, err := Target("linux").Snapshot(doc.World(), f.Values)
	if err != nil {
		t.Fatal(err)
	}
	windows, err := Target("windows").Snapshot(doc.World(), f.Values)
	if err != nil {
		t.Fatal(err)
	}
	if err = doc.Save(); err != nil {
		t.Fatal(err)
	}
	if err = doc.Close(); err != nil {
		t.Fatal(err)
	}
	saved, err := Target("linux").Compile(root, scene, "")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(live, saved) {
		t.Fatal("Play and export disagree")
	}
	path := filepath.Join(root, "harbor.stage.json")
	if err = os.WriteFile(path, saved, 0600); err != nil {
		t.Fatal(err)
	}
	s, err := harborstage.Read(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Groups) != 1 || s.Groups[0].Index != 1 || len(s.Groups[0].Nodes) != 2 || s.Groups[0].Nodes[1].Op != gameplay.Light {
		t.Fatalf("graph lost: %+v", s.Groups)
	}
	if s.Shops[6] != pos || s.Hour != 12.5 || s.Weather.Sky != "rain" || s.Camera[1].Rotation.V[1] >= 0 || !s.ReflectBuildings {
		t.Fatalf("invalid stage %+v", s)
	}
	if s.Quality != "high" || !s.Ripples || s.ReflectionSize != 1536 || !s.Adaptive || !s.GI || s.PuddleReflections != .88 {
		t.Fatal("Windows overrides leaked into Linux")
	}
	exported, err := Target("windows").Compile(root, scene, "")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(windows, exported) {
		t.Fatal("Windows Play and export disagree")
	}
	if err := os.WriteFile(path, exported, 0600); err != nil {
		t.Fatal(err)
	}
	w, err := harborstage.Read(path)
	if err != nil {
		t.Fatal(err)
	}
	if w.Quality != "low" || w.Ripples || w.ReflectionSize != 512 || w.Adaptive || w.GI || !w.ReflectBuildings || w.Hour != s.Hour || w.PuddleReflections != .25 {
		t.Fatalf("incorrect Windows settings %+v", w)
	}
}
