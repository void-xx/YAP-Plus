package class

import rl "github.com/gen2brain/raylib-go/raylib"

type Ball struct {
	origin   rl.Vector2
	Position rl.Vector2
	Velocity rl.Vector2
	Radius   float32
}

func MakeBall(x, y float32, radius float32) Ball {
	ret := Ball{}

	ret.Position = rl.NewVector2(x, y)
	ret.Radius = radius

	ret.origin = ret.Position

	return ret
}

func (self *Ball) Update(delta float32) {
	actualSpeed := rl.Vector2Scale(self.Velocity, delta)
	screenHeight := rl.GetScreenHeight()

	self.Position = rl.Vector2Add(self.Position, actualSpeed)

	if self.Position.Y-self.Radius <= 0 ||
		self.Position.Y+self.Radius >= float32(screenHeight) {
		self.Velocity.Y *= -1
	}
}

func (self *Ball) Reset() {
	self.Position = self.origin
}

func (self Ball) Draw(color rl.Color) {
	rl.DrawCircleV(self.Position, self.Radius, color)
}
