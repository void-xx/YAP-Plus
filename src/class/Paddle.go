package class

import rl "github.com/gen2brain/raylib-go/raylib"

type movementState int

const (
	PaddleIdle movementState = iota
	PaddleUp
	PaddleDown
)

type Paddle struct {
	Position  rl.Vector2
	Dimension rl.Vector2
	Speed     float32
	State     movementState
}

func (self Paddle) Draw(color rl.Color) {
	rl.DrawRectangleV(self.Position, self.Dimension, color)
}

func (self *Paddle) Update(delta float32) {
	State := self.State

	switch State {
	case PaddleUp:
		self.Position.Y -= self.Speed * delta
	case PaddleDown:
		self.Position.Y += self.Speed * delta
	}

	if self.Position.Y <= 0 {
		self.Position.Y = 0
	}

	if self.Position.Y+self.Dimension.Y >= float32(rl.GetScreenHeight()) {
		self.Position.Y = float32(rl.GetScreenHeight()) - self.Dimension.Y
	}
}
