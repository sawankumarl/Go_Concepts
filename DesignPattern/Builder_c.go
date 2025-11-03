package main

// import (
// 	"fmt"
// )

// // product
// type car struct {
// 	wheels int
// 	color  string
// }

// // builder
// type carBuilder struct {
// 	cv car
// }

// func (cb *carBuilder) setWheels(wheels int) *carBuilder {
// 	cb.cv.wheels = wheels
// 	return cb
// }

// func (cb *carBuilder) setColor(color string) *carBuilder {
// 	cb.cv.color = color
// 	return cb
// }

// func (cb *carBuilder) build() car {
// 	return cb.cv // corrected line
// }

// func main() {
// 	car := (&carBuilder{}). //
// 				setWheels(4).
// 				setColor("Red").
// 				build()
// 	fmt.Println(car)
// }
