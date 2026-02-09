package main

import (
	"math"
	"testing"
)

func TestRectangle(t *testing.T) {
	rect := Rectangle{Width: 10, Height: 5}

	t.Run("Area", func(t *testing.T) {
		got := rect.Area()
		want := 50.0
		if got != want {
			t.Errorf("got %.2f want %.2f", got, want)
		}
	})

	t.Run("Perimeter", func(t *testing.T) {
		got := rect.Perimeter()
		want := 30.0
		if got != want {
			t.Errorf("got %.2f want %.2f", got, want)
		}
	})

	t.Run("Scale", func(t *testing.T) {
		rect.Scale(2)
		if rect.Width != 20 || rect.Height != 10 {
			t.Errorf("Scale failed: got width %.2f height %.2f", rect.Width, rect.Height)
		}
	})
}

func TestCircle(t *testing.T) {
	circ := Circle{Radius: 10}

	t.Run("Area", func(t *testing.T) {
		got := circ.Area()
		want := math.Pi * 100
		if got != want {
			t.Errorf("got %.2f want %.2f", got, want)
		}
	})

	t.Run("Perimeter", func(t *testing.T) {
		got := circ.Perimeter()
		want := 2 * math.Pi * 10
		if got != want {
			t.Errorf("got %.2f want %.2f", got, want)
		}
	})

	t.Run("Scale", func(t *testing.T) {
		circ.Scale(0.5)
		if circ.Radius != 5.0 {
			t.Errorf("Scale failed: got %.2f want 5.0", circ.Radius)
		}
	})
}

func TestTriangle(t *testing.T) {
	tri := Triangle{Base: 10, Height: 10}

	t.Run("Area", func(t *testing.T) {
		got := tri.Area()
		want := 50.0
		if got != want {
			t.Errorf("got %.2f want %.2f", got, want)
		}
	})

	t.Run("Perimeter", func(t *testing.T) {
		// Based on the requirement: equilateral (3 * base)
		got := tri.Perimeter()
		want := 30.0
		if got != want {
			t.Errorf("got %.2f want %.2f", got, want)
		}
	})

	t.Run("Scale", func(t *testing.T) {
		tri.Scale(3)
		if tri.Base != 30 || tri.Height != 30 {
			t.Errorf("Scale failed: got base %.2f height %.2f", tri.Base, tri.Height)
		}
	})
}
