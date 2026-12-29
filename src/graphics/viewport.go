package graphics

import (
	"fmt"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type Viewport struct {
	width      int32
	height     int32
	panelWidth int32

	circle rl.RenderTexture2D
	square rl.RenderTexture2D
	sphere rl.RenderTexture2D

	font        rl.Font
	regularFont rl.Font

	camera rl.Camera3D
}

func NewViewport(width, height int32) *Viewport {
	panelWidth := width / 3

	font := rl.LoadFont("assets/fonts/Roboto-Black.ttf")
	regularFont := rl.LoadFont("assets/fonts/Roboto-Regular.ttf")

	return &Viewport{
		width:      width,
		height:     height,
		panelWidth: panelWidth,

		circle: rl.LoadRenderTexture(panelWidth, height),
		square: rl.LoadRenderTexture(panelWidth, height),
		sphere: rl.LoadRenderTexture(panelWidth, height),

		font:        font,
		regularFont: regularFont,

		camera: rl.Camera3D{
			Position:   rl.NewVector3(4, 3, 5),
			Target:     rl.NewVector3(0, 0, 0),
			Up:         rl.NewVector3(0, 1, 0),
			Fovy:       45,
			Projection: rl.CameraPerspective,
		},
	}
}

func (v *Viewport) Draw(
	radius int,
	length, square, volume float64,
) {
	visualRadius := float32(radius) * 12

	maxRadius := float32(v.panelWidth) * 0.35

	if visualRadius > maxRadius {
		visualRadius = maxRadius
	}

	centerX := float32(v.panelWidth) / 2
	centerY := float32(v.height) / 2

	// ==========================================
	// VIEWPORT 1: CIRCLE LENGTH
	// ==========================================

	rl.BeginTextureMode(v.circle)
	rl.ClearBackground(rl.RayWhite)

	// TITLE
	rl.DrawTextEx(
		v.font,
		"CIRCLE LENGTH",
		rl.NewVector2(15, 20),
		24, 1, rl.DarkBlue,
	)

	// RADIUS
	rl.DrawTextEx(
		v.regularFont,
		fmt.Sprintf("Radius: R = %d", radius),
		rl.NewVector2(15, 55),
		19, 1, rl.DarkGreen,
	)

	// FORMULA
	rl.DrawTextEx(
		v.regularFont,
		"Formula: L = 2 x pi x R",
		rl.NewVector2(15, 85),
		17, 1, rl.DarkGray,
	)

	// CIRCLE
	rl.DrawCircleLines(
		int32(centerX),
		int32(centerY),
		visualRadius,
		rl.Blue,
	)

	// RESULT
	rl.DrawTextEx(
		v.font,
		fmt.Sprintf("L = %.2f", length),
		rl.NewVector2(15, float32(v.height-45)),
		21, 1, rl.Blue,
	)

	rl.EndTextureMode()

	// ==========================================
	// VIEWPORT 2: CIRCLE AREA
	// ==========================================

	rl.BeginTextureMode(v.square)
	rl.ClearBackground(rl.RayWhite)

	// TITLE
	rl.DrawTextEx(
		v.font,
		"CIRCLE AREA",
		rl.NewVector2(15, 20),
		24, 1, rl.DarkBlue,
	)

	// RADIUS
	rl.DrawTextEx(
		v.regularFont,
		fmt.Sprintf("Radius: R = %d", radius),
		rl.NewVector2(15, 55),
		19, 1, rl.DarkGreen,
	)

	// FORMULA
	rl.DrawTextEx(
		v.regularFont,
		"Formula: S = pi x R^2",
		rl.NewVector2(15, 85),
		17, 1, rl.DarkGray,
	)

	// CIRCLE AREA
	rl.DrawCircleV(
		rl.NewVector2(centerX, centerY),
		visualRadius,
		rl.NewColor(70, 150, 230, 120),
	)

	rl.DrawCircleLines(
		int32(centerX),
		int32(centerY),
		visualRadius,
		rl.Blue,
	)

	// RESULT
	rl.DrawTextEx(
		v.font,
		fmt.Sprintf("S = %.2f", square),
		rl.NewVector2(15, float32(v.height-45)),
		21, 1, rl.Blue,
	)

	rl.EndTextureMode()

	// ==========================================
	// VIEWPORT 3: SPHERE VOLUME
	// ==========================================

	rl.BeginTextureMode(v.sphere)
	rl.ClearBackground(rl.RayWhite)

	// TITLE
	rl.DrawTextEx(
		v.font,
		"SPHERE VOLUME",
		rl.NewVector2(15, 20),
		24, 1, rl.DarkBlue,
	)

	// RADIUS
	rl.DrawTextEx(
		v.regularFont,
		fmt.Sprintf("Radius: R = %d", radius),
		rl.NewVector2(15, 55),
		19, 1, rl.DarkGreen,
	)

	// FORMULA
	rl.DrawTextEx(
		v.regularFont,
		"Formula: V = (4/3) x pi x R^3",
		rl.NewVector2(15, 85),
		17, 1, rl.DarkGray,
	)

	// SPHERE
	sphereRadius := visualRadius * 0.012

	rl.BeginMode3D(v.camera)

	rl.DrawSphere(
		rl.NewVector3(0, 0, 0),
		sphereRadius,
		rl.Blue,
	)

	rl.DrawSphereWires(
		rl.NewVector3(0, 0, 0),
		sphereRadius,
		16, 16,
		rl.DarkBlue,
	)

	rl.DrawGrid(10, 1)

	rl.EndMode3D()

	// RESULT
	rl.DrawTextEx(
		v.font,
		fmt.Sprintf("V = %.2f", volume),
		rl.NewVector2(15, float32(v.height-45)),
		21, 1, rl.Blue,
	)

	rl.EndTextureMode()

	// ==========================================
	// DRAW ALL VIEWPORTS ON SCREEN
	// ==========================================

	textures := []rl.RenderTexture2D{
		v.circle,
		v.square,
		v.sphere,
	}

	for i, texture := range textures {

		source := rl.Rectangle{
			X:      0,
			Y:      0,
			Width:  float32(v.panelWidth),
			Height: -float32(v.height),
		}

		position := rl.NewVector2(
			float32(i)*float32(v.panelWidth),
			0,
		)

		rl.DrawTextureRec(
			texture.Texture,
			source,
			position,
			rl.White,
		)
	}

	// ==========================================
	// SEPARATORS
	// ==========================================

	rl.DrawLine(
		v.panelWidth, 0,
		v.panelWidth, v.height,
		rl.Gray,
	)

	rl.DrawLine(
		v.panelWidth*2, 0,
		v.panelWidth*2, v.height,
		rl.Gray,
	)
}

func (v *Viewport) Close() {
	rl.UnloadRenderTexture(v.circle)
	rl.UnloadRenderTexture(v.square)
	rl.UnloadRenderTexture(v.sphere)

	rl.UnloadFont(v.font)
	rl.UnloadFont(v.regularFont)
}
