package game

import (
	"fmt"
	"math"

	"github.com/go-gl/mathgl/mgl32"
)

// A fixed camera never moves the player through a shop trigger.
type viewpoint struct{ x, z, yaw, tilt float32 }

// Captures and the live player share the same path. Simulation ticks
// move the player. A fractional sample moves only the camera.
type walkRoute struct {
	pose  func(float32) viewpoint
	ticks int
}

var routes = map[string]walkRoute{
	"lane":     {func(t float32) viewpoint { return viewpoint{z: startZ - (startZ+10)*t} }, 12 * 60},
	"market":   {marketPose, 18 * 60},
	"ferns":    {fernPose, 6 * 60},
	"ascent":   {ascentPose, 14 * 60},
	"delivery": {deliveryPose, 10 * 60},
	"postcard": {postcardPose, 7 * 60},
	"sobrados": {sobradosPose, 14 * 60},
	"galerias": {galeriasPose, 12 * 60},
	"subida":   {subidaPose, 14 * 60},
	"orla":     {orlaPose, 12 * 60},
	"pegadas":  {footprintPose, 8 * 60},
}

// Face uphill from the working quay, easing into the level square.
func subidaPose(t float32) viewpoint {
	turn := ease(t)
	return viewpoint{
		x:    .62 - 1.42*turn,
		z:    -13.64 + 25.72*(.25*t+.75*turn),
		yaw:  math.Pi + .072 - .15*turn,
		tilt: .145 - .085*ease((t-.62)/.38),
	}
}

// Approach the clock, turn towards the pottery shop and pass the cafe.
func galeriasPose(t float32) viewpoint {
	start := viewpoints["galeria"]
	turn := ease((t - .092) / .526)
	out := ease((t - .61) / .39)
	return viewpoint{
		x:    start.x - .638*turn + 1.14*out,
		z:    start.z - 10.4*(.58*t+.42*ease(t)),
		yaw:  start.yaw - 1.069*turn + .434*out,
		tilt: start.tilt + .178*turn - .294*out,
	}
}

// Walk past the end of the bakery block. Look up as the balconies
// turn into profile, then turn to follow the storefronts along the lane.
func sobradosPose(t float32) viewpoint {
	start := viewpoints["sobrado"]
	turn := ease((t - .095) / .49)
	end := ease((t - .55) / .44)
	return viewpoint{
		x:    start.x - 1.84*turn,
		z:    start.z - 14.12*(.63*t+.37*ease(t)),
		yaw:  start.yaw + .647*turn - .386*end,
		tilt: start.tilt + .164*turn - .227*end,
	}
}

// Walk a shallow arc on the street side of the parked scooter.
// Keep a normal walking height, including on the first manual step.
func postcardPose(t float32) viewpoint {
	u := ease(t)
	angle := .64 + 1.96*u
	sn, cs := math.Sincos(float64(angle))
	r := 1.41 + 1.94*(u-.5)*(u-.5)
	return viewpoint{
		x: scooterX - r*float32(sn), z: scooterZ + r*float32(cs),
		yaw: angle, tilt: (-.91 + .20*float32(sn)) / r,
	}
}

// Approach the bakery sign, lower the gaze toward the frame and carry
// on around the front wheel. Six seconds in, pass the bicycle preset
// without stopping or changing the angular velocity at the join.
func deliveryPose(t float32) viewpoint {
	side := viewpoints["bicycle"]
	const start = .51
	approach := ease(t / .6)
	angle := start + (side.yaw-start)*ease(t)/ease(.6)
	sn, cs := math.Sincos(float64(angle))
	radius := bikeX - side.x + 3.54*(1-approach)
	return viewpoint{
		x: bikeX - radius*float32(sn), z: bikeZ + radius*float32(cs), yaw: angle,
		tilt: (.61*(1-approach) + side.tilt*(bikeX-side.x)*approach) / radius,
	}
}

// Approach the square, dip toward the steps, then turn back to the bay.
// Both the walk and a capture use the same continuous pose. Leave height
// to pavementHeight so taking the controls mid-flight never moves the eye.
func ascentPose(t float32) viewpoint {
	advance := ease(t / .72)
	turn := ease((t - .72) / .265)
	left := ease(t/.29) - ease((t-.29)/.34)
	lookDown := ease(t/.33) - ease((t-.37)/.25)
	v := viewpoints["square"]
	end := viewpoints["terrace"]
	v.x = -.83*left + .54*ease((t-.39)/.31)*(1-turn)
	v.z += (end.z - v.z) * advance
	v.yaw = (v.yaw - .154*left - .045*advance) * (1 - turn)
	v.tilt = (v.tilt-.29*lookDown-.157*advance)*(1-turn) + end.tilt*turn
	return v
}

type autoWalk struct {
	walkRoute
	tick          int
	loop, reverse bool
}

func (a autoWalk) sample(alpha float32) viewpoint {
	tick := float32(a.tick) + alpha
	if a.reverse {
		tick = float32(a.ticks) - tick
	}
	return a.pose(tick / float32(a.ticks))
}

func (s *harbor) place(v viewpoint) {
	s.x, s.z, s.yaw, s.tilt = v.x, v.z, v.yaw, v.tilt
}

func (s *harbor) startWalk(view string) error {
	path, ok := routes[view]
	if !ok {
		return fmt.Errorf("-autowalk requires -view lane, market, ferns, ascent, delivery, postcard, sobrados, galerias, subida, orla or pegadas")
	}
	s.beginWalk(path)
	return nil
}

func (s *harbor) beginWalk(path walkRoute) {
	s.followWake, s.cinematic = false, false
	s.camera, s.steps = viewpoint{}, 0
	s.prints.travel = 0
	s.auto = autoWalk{walkRoute: path}
	s.place(path.pose(0))
}

var viewpoints = map[string]viewpoint{
	"areia":      {-8.62, -18.62, -1.9, 0},
	"canoa":      {-11.58, -24.35, -2.74, 0},
	"recife":     {17.54, -31.38, 3.6, 0},
	"ondas":      {16.92, -24.89, 1.28, 0},
	"costao":     {11.53, -29.15, 2.64, 0},
	"enseada":    {-26.5, -40.6, 2.59, 0},
	"praia":      {-20.2, -29.3, 2.41, 0},
	"costa":      {29.5, -39.5, -2.55, 0},
	"ilha":       {0, -35.8, math.Pi, 0},
	"serra":      {-16.88, -30.22, 2.81, 0},
	"canal":      {-.71, -18.66, 0, .168},
	"morros":     {19.72, -28.5, -2.745, 0},
	"cume":       {.08, 1.27, math.Pi, .223},
	"farol":      {3.21, -32.13, .49, .172},
	"voo":        {.04, -38.5, math.Pi, .15},
	"galeria":    {-1.37, 12.18, -.81, .266},
	"relogio":    {-3.96, 10.77, -.245, .016},
	"ponteiros":  {-4.39, 10.42, .034, .004},
	"gradil":     {-2.59, 8.4, -1.153, .075},
	"pilastras":  {-1.925, 7.97, -1.3, .095},
	"cafeteria":  {-.84, 4.9, -1.099, .24},
	"mostrador":  {-3.92, 7.53, -2.91, .073},
	"livreiro":   {2.295, 8.766, 1.031, .356},
	"arcada":     {-2.63, 11.94, -.645, .341},
	"entalhes":   {7.05, 13.14, .226, .04},
	"ferro":      {6.25, 12.70, .46, .075},
	"sobrado":    {2.06, 15.61, .759, .188},
	"azulejos":   {-.85, 12.64, -1.143, .185},
	"varandas":   {.08, 5.13, 1.153, .357},
	"esquina":    {1.07, -20.2, 2.169, .147},
	"casario":    {-2.27, 19.71, -2.278, .171},
	"sacada":     {3.24, 13.64, .818, .198},
	"ladeira":    {1.55, 19.81, 2.24, .13},
	"cantaria":   {-.34, 1.9, 1.53, .212},
	"limoeiro":   {-3.18, 12.18, -2.20, -.164},
	"gelados":    {-1.43, 11.84, -2.523, -.037},
	"casquinhas": {-2.93, 13.29, -2.01, -.341},
	"taca":       {-2.35, 14.16, -2.183, -.294},
	"ferragens":  {-2.283, 13.585, -2.16, -.198},
	"verao":      {-1.39, 11.72, -2.411, -.057},
	"largo":      {-.04, 11.145, -2.354, .031},
	"ceramica":   {-4.32, 7.64, -1.570796, -.019},
	"bilha":      {-5.445, 8.233, -1.737, -.14},
	"travessa":   {-5.603, 7.64, -1.570796, -.057},
	"galo":       {-5.453, 7.025, -1.394, -.055},
	"olaria":     {-4.34, 7.64, -1.570796, -.03},
	"sala":       {4.73, -12.36, 1.571, -.122},
	"viela":      {-3.797, 8.908, -1.087, -.044},
	"armazem":    {-4.53, -12.11, -1.44, -.129},
	"mergulho":   {-5.48, -12.36, -1.571, -.073},
	"peixaria":   {4.36, -7.66, 1.733, -.209},
	"pargos":     {5.56, -6.782, 1.799, -.835},
	"sapateiras": {5.56, -7.99, 1.35, -.82},
	"balanca":    {5.624, -7.38, 1.571, -.12},
	"pescado":    {4.36, -7.38, 1.571, -.18},
	"cafe":       {x: .43 - setback, z: 4.91, yaw: -1.04},
	"counter":    {-3.69, 3.12, -.985, -.334},
	"torra":      {-4.88, 3.13, -1.28, -.142},
	"esplanada":  {-3.19, 3.025, -1.36, -.292},
	"marujo":     {-4.225, 2.85, -2.285, -.252},
	"breakfast":  {-4.989, 2.82, -.318, -.448},
	"orchard":    {4.096, -2.16, 1.39, -.258},
	"quitanda":   {3.835, -2.45, 1.570796, -.183},
	"uvas":       {4.999, -3.151, 1.67, -.328},
	"abacaxi":    {4.83, -2.45, 1.570796, -.171},
	"bananas":    {4.982, -1.714, 1.43, -.311},
	"safra":      {3.935, -2.45, 1.570796, -.183},
	"fruit":      {2.362, -.814, 1.044, -.073},
	"livraria":   {4.51, 7.47, 1.662, -.117},
	"caravela":   {5.143, 7.392, 1.797, -.081},
	"atlas":      {5.638, 7.115, 1.034, -.589},
	"globo":      {-5.432, -2.219, -1.441, -.047},
	"orquideas":  {-4.59, -7.31, -1.54, -.07},
	"orquidario": {-4.59, -7.36, -1.571, -.072},
	"falena":     {-5.525, -7.416, -1.652, -.014},
	"pintada":    {-5.62, -6.79, -1.821, -.154},
	"cattleya":   {-5.56, -8.019, -1.5, -.157},
	"girassois":  {-4.49, -6.967, -1.79, -.144},
	"cesto":      {-4.162, -6.895, -1.642, -.393},
	"buques":     {-4.172, -6.962, -1.51, -.22},
	"flowers":    {-3.629, -7.26, -1.486, -.272},
	"hortensia":  {-4.6, -7.175, -1.302, -.306},
	"regador":    {-4.782, -8.088, -1.637, -.467},
	"florist":    {-3.58, -6.55, -1.19, -.225},
	"balcony":    {1.016, 1.784, .94, .44},
	"bread":      {4.12, 3.61, 1.16, -.174},
	"bakery":     {x: setback - .32, z: 4.91, yaw: 1.06},
	"shopfront":  {x: 3.42, z: 2.24, yaw: 1.305, tilt: -.093},
	"palms":      {.4, 9.53, .69, -.16},
	"planter":    {2.18, 7.67, .65, -.48},
	"mosaic":     {4.29, 8.23, -.076, -.56},
	"garden":     {4.19, 6.28, .555, -.395},
	"cormorant":  {-2.82, skiffZ + 1.51, .09, -.115},
	"creel":      {-3.96, skiffZ + .67, .313, -.617},
	"broadside":  {-2.53, skiffZ + 2.73, -.062, -.259},
	"skiff":      {x: -1.06, z: skiffZ + 3.89, yaw: -.369, tilt: -.427},
	"rays":       {x: -1.15, z: 10.8, yaw: .12, tilt: .12},
	"cargo":      {x: .04, z: -14.03, yaw: .849, tilt: -.347},
	"tabby":      {x: .796, z: -16.57, yaw: 1.385, tilt: -.29},
	"citrus":     {x: 1.175, z: -15.355, yaw: 1.77, tilt: -1.26},
	"lantern":    {x: -1.81, z: -14.118, yaw: -.281, tilt: -.27},
	"crabs":      {x: -.815, z: -16.782, yaw: -1.035, tilt: -.89},
	"tackle":     {x: -.36, z: -13.88, yaw: -.734, tilt: -.347},
	"catch":      {x: .61, z: -17.38, yaw: 1.295, tilt: -.56},
	"marketday":  {x: .26, z: -16.575, yaw: 1.31, tilt: -.493},
	"gull":       {x: 2.21, z: -17.765, yaw: .88, tilt: -.54},
	"lifebuoy":   {x: 3.17, z: -16.92, yaw: -.21, tilt: -.665},
	"quay":       {z: -11.4},
	"bay":        {x: -.52, z: -17.74, tilt: -.037},
	"rig":        {8.9, -27, -.875, .129},
	"canopy":     {-.84, 10.64, .42, .769},
	"inland":     {z: -1.5, yaw: math.Pi},
	"encosta":    {x: -8.1, z: 11.65, yaw: -1.59, tilt: .154},
	"mangueira":  {x: -11.69, z: 11.78, yaw: -1.746, tilt: .219},
	"mangas":     {x: -17.18, z: 11.58, yaw: -1.552, tilt: .119},
	"epifita":    {x: -18.89, z: 13.19, yaw: -1.71, tilt: .025},
	"pedras":     {x: -15.92, z: 13.57, yaw: -1.962, tilt: -.24},
	"cacho":      {x: -18.58, z: 12.20, yaw: -1.795, tilt: -.021},
	"florada":    {x: -19.05, z: 9.1, yaw: -1.713, tilt: .089},
	"ipes":       {x: -11.7, z: 14.6, yaw: -1.41, tilt: .195},
	"mata":       {x: -14.4, z: 11.35, yaw: -1.77, tilt: .307},
	"submata":    {x: -15.57, z: 12.55, yaw: -1.935, tilt: .028},
	"bromelias":  {x: -17.18, z: 13.25, yaw: -1.926, tilt: -.206},
	"guaimbe":    {x: -17.81, z: 11.23, yaw: -2.11, tilt: -.112},
	"restinga":   {x: -15.78, z: 4.7, yaw: -1.92, tilt: .196},
	"coqueiral":  {x: -19, z: -2.8, yaw: -2.169, tilt: .165},
	"amendoeira": {x: -24.84, z: -1.66, yaw: -2.14, tilt: .08},
	"mirante":    {x: -12, z: 10.6, yaw: -1.73, tilt: .05},
	"jardim":     {x: 2.13, z: 19.68},
	"heliconia":  {x: 1.21, z: 21.74},
	"anturio":    {x: .25, z: 22.19},
	"faial":      {x: -.36, z: 22.76},
	"maranta":    {x: -4.28, z: 14.53},
	"capela":     {x: 2.09, z: 17.54, yaw: -2.894, tilt: .225},
	"portada":    {x: .66, z: 20.95, yaw: math.Pi, tilt: .061},
	"vitral":     {x: .66, z: 22.93, yaw: math.Pi},
	"sino":       {x: -3.431, z: 22.65, yaw: 2.984, tilt: .205},
	"sereno":     {x: .13, z: 8.64, yaw: math.Pi, tilt: .185},
	"arandelas":  {x: 1.48, z: 16.46, yaw: 2.615, tilt: -.183},
	"square":     {z: startZ, yaw: math.Pi, tilt: .244},
	"terrace":    {z: 22.38, tilt: -.046},
	"sign":       {x: 2.4, z: 3.46, yaw: .849, tilt: .436},
	"signback":   {x: 4.16, z: -1.09, yaw: 2.865, tilt: .524},
	"scooter":    {1.615, -8.785, 1.76, -.349},
	"helmet":     {2.799, -8.516, 1.837, -.383},
	"valise":     {2.887, -7.491, .836, -.6},
	"bicycle":    {x: 1.27, z: 3.52, yaw: math.Pi / 2, tilt: -.36},
	"waterfront": {z: -27.6, yaw: math.Pi},
}

func (s *harbor) selectView(name string) error {
	if name == "flight" {
		name = "cormorant"
	}
	s.followWake = name == "wake"
	switch name {
	case "ferns", "ascent", "delivery", "postcard", "sobrados", "galerias", "subida", "orla", "pegadas":
		s.camera = viewpoint{}
		s.place(routes[name].pose(0))
	case "lane", "market", "timelapse", "wake":
		s.camera = viewpoint{}
	default:
		v, ok := viewpoints[name]
		if !ok {
			return fmt.Errorf("unknown view %q", name)
		}
		s.camera = v
	}
	return nil
}

func (s *harbor) nextCargoView() {
	s.inspect("cargo", "tackle", "catch", "gull", "marketday", "tabby", "citrus", "lifebuoy", "lantern", "crabs")
}

func (s *harbor) inspect(views ...string) {
	current := s.camera
	if s.followWake || s.cinematic {
		current = viewpoint{}
	}
	s.followWake, s.cinematic = false, false
	for i, name := range views {
		if current == viewpoints[name] {
			s.camera = viewpoint{}
			if i+1 < len(views) {
				s.camera = viewpoints[views[i+1]]
			}
			return
		}
	}
	s.camera = viewpoints[views[0]]
}

func (s *harbor) nextView() {
	s.followWake = false
	previous := viewpoint{}
	for _, name := range [...]string{"quay", "bay", "rig", "canopy", "inland", "square", "terrace", "waterfront", "bicycle", "sign"} {
		if s.camera == previous {
			s.camera = viewpoints[name]
			return
		}
		previous = viewpoints[name]
	}
	s.camera = viewpoint{}
}

func (b boatPose) wakeCamera() (eye, forward vec) {
	// Follow the horizontal course without inheriting hull pitch and roll.
	eye = b.center.Sub(b.along.Mul(8.75)).Add(b.across.Mul(7.3)).Add(vec{0, 8.7, 0})
	return eye, b.center.Sub(b.along.Mul(1.15)).Add(vec{0, 1.75, 0}).Sub(eye)
}

// Attach display cameras to their shop landing, not to the ground
// directly below the lens. A close-up can cross the stairs beside it.
func (s *harbor) shopPose(slot int, origin, eye, target vec) (vec, vec) {
	anchor := origin
	if s.stage != nil {
		anchor = s.stage.Shops[slot]
	}
	offset := anchor.Sub(origin)
	offset[1] += walkLevel(anchor[2], false)
	eye = s.groupPoint(slot, eye.Add(offset))
	target = s.groupPoint(slot, target.Add(offset))
	return eye, target.Sub(eye)
}

func (s *harbor) cameraPose() (eye, forward vec) {
	switch s.camera {
	case viewpoints["areia"]:
		eye = vec{s.camera.x, .62, s.camera.z}
		return eye, vec{-10.84, -.11, -19.99}.Sub(eye)
	case viewpoints["canoa"]:
		v := s.camera
		eye = vec{v.x, 1.46, v.z}
		return eye, vec{canoeX, .32, canoeZ}.Sub(eye)
	case viewpoints["ondas"]:
		// Keep the horizon and the waterline fixed in the frame. From this
		// angle a crest passes across the lens before reaching the reef.
		eye = vec{s.camera.x, seaLevel + .77, s.camera.z}
		return eye, vec{11.6, seaLevel + .04, -26.42}.Sub(eye)
	case viewpoints["recife"]:
		eye = vec{s.camera.x, 3.47, s.camera.z}
		return eye, vec{14.96, -.68, -27.47}.Sub(eye)
	case viewpoints["costao"]:
		v := s.camera
		eye = vec{v.x, .86, v.z}
		return eye, vec{13.08, -.47, beachLine(13.08) - 4.64}.Sub(eye)
	case viewpoints["enseada"], viewpoints["praia"], viewpoints["costa"]:
		v := s.camera
		eye = vec{v.x, 14.55, v.z}
		aim := vec{-.35, 4.35, -5.6}
		if v == viewpoints["praia"] {
			eye[1] = 2.17
			aim = vec{-11.35, 3.28, -15.16}
		}
		if v == viewpoints["costa"] {
			eye[1] = 18.1
			aim = vec{3.2, 3.9, -3}
		}
		return eye, aim.Sub(eye)
	case viewpoints["ilha"], viewpoints["serra"], viewpoints["morros"], viewpoints["voo"]:
		v := s.camera
		eye = vec{v.x, 10.5, v.z}
		aim := vec{0, 9.8, 14}
		if v == viewpoints["serra"] {
			eye[1] = 6.48
			aim[1] = 8.75
		}
		if v == viewpoints["morros"] {
			eye[1] = 14.6
			aim[1] = 10.1
		}
		if v == viewpoints["voo"] {
			// A continuous orbit over water, independent of the walking controller.
			sn, cs := math.Sincos(float64(s.seconds) * math.Pi / 12)
			eye = vec{21 * float32(cs), 10.5 + 4.1*float32(sn), -35 + 5*float32(cs*cs)}
		}
		return eye, aim.Sub(eye)
	case viewpoints["jardim"], viewpoints["heliconia"], viewpoints["anturio"], viewpoints["faial"], viewpoints["maranta"]:
		v := s.camera
		eye = vec{v.x, 2.48, v.z}
		aim := vec{.63, 2.7, 23.75}
		switch v {
		case viewpoints["heliconia"]:
			eye[1], aim = 2.39, vec{2.267, 2.29, 23.511}
		case viewpoints["anturio"]:
			eye[1], aim = 2.47, vec{-.933, 2.2, 23.634}
		case viewpoints["faial"]:
			eye[1], aim = 1.98, vec{-.933, 1.83, 23.634}
		case viewpoints["maranta"]:
			eye[1], aim = 1.25, vec{-3.93, 1.07, 17.09}
		}
		eye[1] += highStreet
		aim[1] += highStreet
		return eye, aim.Sub(eye)
	case viewpoints["capela"], viewpoints["portada"], viewpoints["vitral"], viewpoints["sino"]:
		v := s.camera
		height := float32(2.66)
		switch v {
		case viewpoints["portada"]:
			height = terraceY + 1.48
		case viewpoints["vitral"]:
			height = terraceY + 4.29
		case viewpoints["sino"]:
			height = terraceY + 6.67
		}
		sn, cs := math.Sincos(float64(v.yaw))
		return vec{v.x, height + highStreet, v.z}, vec{float32(sn), v.tilt, -float32(cs)}
	case viewpoints["limoeiro"], viewpoints["gelados"], viewpoints["taca"], viewpoints["casquinhas"], viewpoints["ferragens"], viewpoints["verao"], viewpoints["largo"]:
		eye, forward = s.gelatoCamera()
		eye[1] += highStreet
		return
	case viewpoints["ceramica"], viewpoints["bilha"], viewpoints["travessa"], viewpoints["galo"], viewpoints["olaria"], viewpoints["sala"], viewpoints["viela"]:
		return s.ceramicCamera()
	case viewpoints["orquideas"], viewpoints["orquidario"], viewpoints["falena"], viewpoints["pintada"], viewpoints["cattleya"],
		viewpoints["buques"], viewpoints["girassois"], viewpoints["cesto"],
		viewpoints["flowers"], viewpoints["hortensia"], viewpoints["regador"]:
		return s.floristCamera()
	case viewpoints["orchard"], viewpoints["quitanda"], viewpoints["uvas"], viewpoints["abacaxi"], viewpoints["bananas"], viewpoints["safra"]:
		return s.produceCamera()
	case viewpoints["mergulho"], viewpoints["armazem"], viewpoints["peixaria"], viewpoints["pargos"], viewpoints["sapateiras"], viewpoints["balanca"], viewpoints["pescado"]:
		return s.marineCamera()
	}
	if s.camera == viewpoints["torra"] {
		eye, forward = s.coffeeCamera()
		eye[1] += walkLevel(s.cafeBase[2], false)
		return
	}
	if s.camera == viewpoints["cormorant"] && s.skiff.bird.mesh != 0 {
		return flightCamera(s.seconds)
	}
	v := s.camera
	bob := float32(0)
	if v == (viewpoint{}) {
		v = viewpoint{s.x, s.z, s.yaw, s.tilt}
		bob = .03 * float32(math.Sin(float64(s.steps)))
	}
	sn, cs := math.Sincos(float64(v.yaw))
	height := float32(1.54)
	if s.camera == viewpoints["submata"] {
		height = 1.06
	} else if s.camera == viewpoints["bromelias"] {
		height = .86
	} else if s.camera == viewpoints["guaimbe"] {
		height = .99
	} else if s.camera == viewpoints["relogio"] || s.camera == viewpoints["ponteiros"] {
		height = clockY - .04
	} else if s.camera == viewpoints["mostrador"] {
		height = clockY - .19
	} else if s.camera == viewpoints["gradil"] {
		height = 3.49
	} else if s.camera == viewpoints["ferro"] {
		height = 4.01
	} else if s.camera == viewpoints["florada"] {
		height = 3.26
	} else if s.camera == viewpoints["epifita"] {
		height = 2.178
	} else if s.camera == viewpoints["pedras"] {
		height = .68
	} else if s.camera == viewpoints["cacho"] {
		height = 1.91
	} else if s.camera == viewpoints["mangas"] {
		height = 2.25
	} else if s.camera == viewpoints["mangueira"] {
		height = 2.04
	} else if s.camera == viewpoints["ipes"] {
		height = 2.49
	} else if s.camera == viewpoints["mata"] {
		height = 3.22
	} else if s.camera == viewpoints["restinga"] {
		height = max(4.34, s.seabed(v.x, v.z)+2.8)
	} else if s.camera == viewpoints["coqueiral"] {
		height = max(2.89, s.seabed(v.x, v.z)+1.75)
	} else if s.camera == viewpoints["amendoeira"] {
		height = max(3.52, s.seabed(v.x, v.z)+2.1)
	} else if s.camera == viewpoints["mirante"] {
		height = 5.3
	} else if s.camera == viewpoints["cormorant"] {
		height = .51
	} else if s.camera == viewpoints["creel"] {
		height = .532
	} else if s.camera == viewpoints["broadside"] {
		height = .82
	} else if s.camera == viewpoints["tabby"] {
		// Crouch to the cat's eye level for this close-up only.
		height = 1.12
	} else if s.camera == viewpoints["lantern"] {
		height = 1.138
	} else if s.camera == viewpoints["livraria"] {
		height = 1.303
	} else if s.camera == viewpoints["caravela"] {
		height = 1.224
	} else if s.camera == viewpoints["atlas"] {
		height = 1.394
	} else if s.camera == viewpoints["globo"] {
		height = 1.228
	} else if s.camera == viewpoints["marujo"] {
		height = .415
	} else if s.camera == viewpoints["breakfast"] {
		height = 1.091
	} else if s.camera == viewpoints["esplanada"] {
		height = .948
	} else if s.camera == viewpoints["scooter"] {
		height = 1.372
	} else if s.camera == viewpoints["helmet"] {
		height = 1.221
	} else if s.camera == viewpoints["valise"] {
		height = 1.33
	}
	// Coastal lookouts and tree inspections use absolute terrain coordinates.
	ground := pavementHeight(v.x, v.z)
	if mgl32.Abs(v.x) > 10.9 || s.camera == viewpoints["encosta"] {
		ground = localPavement(v.x, v.z)
	}
	if (s.camera == (viewpoint{}) || s.auto.pose != nil) && mgl32.Abs(v.x) > walkHalf && v.z <= beachBack {
		ground = s.beachFloor(v.x, v.z)
	}
	return vec{v.x, height + ground + bob, v.z}, vec{float32(sn), v.tilt, -float32(cs)}
}

// The display and the camera share a frame facing the centre of the square.
const (
	cartX   = -3.056
	cartZ   = 14.166
	cartYaw = 2.13
)

func cartFrame() mgl32.Mat4 {
	return mgl32.Translate3D(cartX, 0, cartZ).Mul4(mgl32.HomogRotate3DY(cartYaw))
}

func (s *harbor) gelatoCamera() (eye, forward vec) {
	var target vec
	// Frame the whole cart from standing height. Start the tour here too.
	wideEye, wideTarget := vec{.53, 1.61, 3.17}, vec{-.015, 1.20, 0}
	switch s.camera {
	case viewpoints["limoeiro"]:
		eye = vec{-3.18, 1.22, 12.18}
		return eye, vec{lemonX, .82, lemonZ}.Sub(eye)
	case viewpoints["largo"]:
		return vec{-.09, 1.49, 11.092}, vec{-2.66, -.066, 3.435}
	case viewpoints["gelados"]:
		eye, target = wideEye, wideTarget
	case viewpoints["casquinhas"]:
		eye, target = vec{.477, 1.363, .768}, vec{.39, 1.146, .256}
	case viewpoints["taca"]:
		eye, target = vec{-.547, 1.322, .687}, vec{-.436, 1.12, .264}
	case viewpoints["ferragens"]:
		// Face the sign squarely. The two ends are now at the same depth.
		eye, target = vec{.04, .613, 1.708}, vec{.04, .613, signDepth}
	case viewpoints["verao"]:
		// Twelve seconds from the full cart down to the counter, then back.
		sn, cs := math.Sincos(float64(s.seconds) * (2 * math.Pi / 12))
		side, near := float32(sn), .5-.5*float32(cs)
		sweep := side * side
		wide := (1 - near) * (1 - sweep)
		eye = vec{.621 * side, 1.364 + .104*near, 2.711 - 1.741*near - 1.072*sweep}
		eye = eye.Add(wideEye.Sub(vec{0, 1.364, 2.711}).Mul(wide))
		target = vec{.476 * side, 1.232 - .135*near - .023*sweep, -.047 + .278*near + .133*sweep}
		target = target.Add(wideTarget.Sub(vec{0, 1.232, -.047}).Mul(wide))
	}
	frame := cartFrame()
	return frame.Mul4x1(eye.Vec4(1)).Vec3(), frame.Mul4x1(target.Sub(eye).Vec4(0)).Vec3()
}

// Follow the two end windows when their shop groups move. The pottery
// tour comes close to each piece and eases back to its starting mark.
func (s *harbor) ceramicCamera() (eye, forward vec) {
	v := s.camera
	slot, origin := 0, vec{-5.96, 0, 7}
	height := float32(1.483)
	switch v {
	case viewpoints["sala"]:
		slot, origin = 9, vec{6.2, 0, -13}
	case viewpoints["viela"]:
		height = 1.63
	case viewpoints["travessa"]:
		height = 1.39
	case viewpoints["bilha"], viewpoints["galo"]:
		height = 1.366
	}
	sn, cs := math.Sincos(float64(v.yaw))
	eye = vec{v.x, height, v.z}
	target := eye.Add(vec{float32(sn), v.tilt, -float32(cs)})
	if v == viewpoints["olaria"] {
		sn, cs = math.Sincos(float64(s.seconds) * (2 * math.Pi / 12))
		x, near := float32(sn), .5-.5*float32(cs)
		off := x * x
		eye = vec{v.x - 1.17*near - .486*off, 1.503 - .098*near - .06*off, v.z + .7*x}
		target = vec{-6.32, 1.431 - .075*near - .116*off, v.z + .768*x}
	}
	return s.shopPose(slot, origin, eye, target)
}

// Frame the fruit stand in the shop's coordinates, including the tilted
// crates in front and the higher shelf along the window.
func (s *harbor) produceCamera() (eye, forward vec) {
	v := s.camera
	height := float32(1.42)
	switch v {
	case viewpoints["orchard"]:
		height = 1.195 + localPavement(v.x, v.z)
	case viewpoints["quitanda"]:
		height = 1.37
	case viewpoints["abacaxi"]:
		height = 1.38
	}
	sn, cs := math.Sincos(float64(v.yaw))
	eye = vec{v.x, height, v.z}
	target := eye.Add(vec{float32(sn), v.tilt, -float32(cs)})
	if v == viewpoints["safra"] {
		// Twelve seconds, left to right with a gentle rise at each end.
		sn, cs = math.Sincos(float64(s.seconds) * (2 * math.Pi / 12))
		lateral, near := float32(sn), .5-.5*float32(cs)
		side := lateral * lateral
		eye = vec{v.x + .925*near + .498*side, 1.37 + .15*side, v.z - .689*lateral}
		target = vec{5.643, 1.058 + .205*near + .029*side, v.z - .637*lateral}
	}
	eye[2] += fruitOffset
	target[2] += fruitOffset
	return s.shopPose(7, vec{5.96, 0, -3}, eye, target)
}

// Carry the eye and its target together if a stage moves either storefront.
func (s *harbor) marineCamera() (eye, forward vec) {
	v := s.camera
	slot, origin := 4, vec{-6.01, 0, -13}
	height := float32(1.381)
	if v != viewpoints["armazem"] && v != viewpoints["mergulho"] {
		slot, origin = 8, vec{5.81, 0, -8}
		height = 1.42
		switch v {
		case viewpoints["sapateiras"]:
			height = 1.68
		case viewpoints["balanca"]:
			height = 1.28
		case viewpoints["pargos"]:
			height = 1.531
		}
	}
	eye = vec{v.x, height, v.z}
	sn, cs := math.Sincos(float64(v.yaw))
	target := eye.Add(vec{float32(sn), v.tilt, -float32(cs)})
	if v == viewpoints["mergulho"] {
		// One eight-second orbit across the porthole and back.
		sn, cs = math.Sincos(float64(s.seconds) * (2 * math.Pi / 8))
		eye = vec{v.x - .072*float32(cs), 1.296 + .063*float32(cs), v.z + .485*float32(sn)}
		target = vec{-6.405, 1.217, -12.36}
	} else if v == viewpoints["pescado"] {
		// Pass each tray and approach the dial halfway through the loop.
		sn, cs = math.Sincos(float64(s.seconds) * (2 * math.Pi / 12))
		offset, near := float32(sn), .5-.5*float32(cs)
		side := offset * offset
		eye = vec{v.x + 1.19*near + .39*side, 1.41 - .14*near + .27*side, v.z - .69*offset}
		target = vec{6.17, 1.09 + .13*near - .12*side, v.z - .805*offset}
	}
	return s.shopPose(slot, origin, eye, target)
}

// Keep the low close-ups in shop space when a stage moves the bench.
// In the moving shot the eye rises from the paving to the tallest flowers
// and returns via the hydrangea, with matching velocity at the loop seam.
func (s *harbor) floristCamera() (eye, forward vec) {
	v := s.camera
	height := float32(1.096)
	switch v {
	case viewpoints["orquideas"]:
		height = 1.565
	case viewpoints["falena"]:
		height = 1.688
	case viewpoints["pintada"]:
		height = 1.505
	case viewpoints["cattleya"]:
		height = 1.49
	case viewpoints["hortensia"]:
		height = 1.04
	case viewpoints["regador"]:
		height = .977
	case viewpoints["girassois"]:
		height = .984
	case viewpoints["cesto"]:
		height = .72
	}
	eye = vec{v.x, height, v.z}
	sn, cs := math.Sincos(float64(v.yaw))
	target := eye.Add(vec{float32(sn), v.tilt, -float32(cs)})
	if v == viewpoints["orquidario"] {
		// A wide establishing shot, the two outer pots at the quarter
		// turns and the white moth orchid at the closest point of the loop.
		sn, cs = math.Sincos(float64(s.seconds) * (2 * math.Pi / 12))
		along, near := float32(sn), .5-.5*float32(cs)
		sweep := along * along
		eye = vec{v.x - 1.05*near - .438*sweep, 1.595 + .16*near - .18*sweep, v.z + .644*along}
		target = vec{-6.265, 1.438 + .265*near - .15*sweep, v.z + .724*along}
	}
	if v == viewpoints["buques"] {
		sn, cs = math.Sincos(float64(s.seconds) * (2 * math.Pi / 10))
		along, rise := float32(sn), .5-.5*float32(cs)
		eye = vec{v.x - .06*along + .20*rise, .59 + .557*rise, v.z + .392*along}
		target = vec{-5.02 - .435*rise, .375 + .485*rise, -6.955 + .205*along}
	}
	eye[2] += flowerOffset
	target[2] += flowerOffset
	return s.shopPose(3, vec{-5.88, 0, -8}, eye, target)
}
