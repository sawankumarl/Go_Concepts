package main

// import (
// 	"fmt"
// )

// type MobileCharge interface {
// 	CharingMob()
// }
// type appleMobile struct{}

// func (a *appleMobile) CharingMob() {
// 	fmt.Print("Charging apple mobile")
// }

// type andriodMobile struct{}

// func (a *andriodMobile) CharingAndriodMob() {
// 	fmt.Print("Charging andriod  mobile")
// }

// type andriodAdpater struct {
// 	andriodMobile *andriodMobile
// }

// func (ad *andriodAdpater) CharingMob() {
// 	ad.andriodMobile.CharingAndriodMob()
// }

// type client struct {
// }

// func (c *client) CharingMobClient(mob MobileCharge) {
// 	mob.CharingMob()
// }

// func main() {

// 	apple := &appleMobile{}
// 	client := &client{}
// 	client.CharingMobClient(apple)

// 	andriodMobile := &andriodMobile{}
// 	andriodAdpater := &andriodAdpater{
// 		andriodMobile: andriodMobile,
// 	}
// 	client.CharingMobClient(andriodAdpater)
// }
