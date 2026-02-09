package main

import "fmt"

func main() {
	rect := Rectangle{Width: 10, Height: 5}
	circ := Circle{Radius: 7}
	tri := Triangle{Base: 10, Height: 8}

	fmt.Printf("Rectangle: Area=%.2f, Perim=%.2f\n", rect.Area(), rect.Perimeter())
	fmt.Printf("Circle: Area=%.2f, Perim=%.2f\n", circ.Area(), circ.Perimeter())

	fmt.Println("Scaling Triangle by factor of 2...")
	tri.Scale(2)
	fmt.Printf("Scaled Triangle: Base=%.2f, Height=%.2f, Area=%.2f\n", tri.Base, tri.Height, tri.Area())
}
