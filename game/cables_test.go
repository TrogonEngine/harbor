package game

import (
	"testing"

	harborstage "github.com/trogonengine/harbor/stage"
	"github.com/trogonengine/trogon/render"
)

func TestMarketCables(t *testing.T) {
	stage := harborstage.Default()
	// Also exercise anchors moved inside the row of lamps in the editor.
	stage.Shops[1][0], stage.Shops[6][0] = -5, 5
	h := stagedOptions(&stage).scene()
	cables := h.populate()
	if _, err := render.CableMesh(cables...); err != nil {
		t.Fatal(err)
	}
	knots := make(map[vec]bool)
	var spans, drops int
	for _, c := range cables {
		if len(c.Points) > 2 {
			spans++
			for _, p := range c.Points {
				knots[p] = true
			}
		}
	}
	for _, c := range cables {
		if len(c.Points) != 2 {
			continue
		}
		drops++
		a, b := c.Points[0], c.Points[1]
		if !knots[a] || a[0] != b[0] || a[2] != b[2] || a[1] <= b[1] {
			t.Fatalf("detached lamp drop %v", c.Points)
		}
	}
	if spans != 4 || drops != 60 {
		t.Fatalf("market has %d spans and %d drops", spans, drops)
	}
}
